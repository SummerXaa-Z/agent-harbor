package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/SummerXaa-Z/agent-harbor/internal/wrap"
)

type spoolFlags struct {
	local bool
	spool string
}

func defaultSpoolDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".harbor", "spool")
}

func addSpoolFlags(flags *flag.FlagSet) *spoolFlags {
	sf := &spoolFlags{}
	flags.BoolVar(&sf.local, "local", false, "read local wrapper audit spool without contacting the server")
	flags.StringVar(&sf.spool, "spool", "", "wrapper audit spool directory (implies --local; default ~/.harbor/spool)")
	return sf
}

// resolveSpoolSource decides whether a read command targets the local wrapper
// spool. Explicit --url or --admin-key flags cannot be mixed with --local or
// --spool; shell environment defaults do not block offline inspection.
func resolveSpoolSource(flags *flag.FlagSet, sf *spoolFlags) (string, bool, error) {
	var spoolExplicit, remoteExplicit bool
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "spool":
			spoolExplicit = true
		case "url", "admin-key":
			remoteExplicit = true
		}
	})
	useLocal := sf.local || spoolExplicit
	if !useLocal {
		return "", false, nil
	}
	if remoteExplicit {
		return "", false, fmt.Errorf("--local/--spool cannot be combined with --url or --admin-key")
	}
	dir := strings.TrimSpace(sf.spool)
	if spoolExplicit && dir == "" {
		return "", false, fmt.Errorf("--spool directory cannot be empty")
	}
	if !spoolExplicit {
		dir = defaultSpoolDir()
	}
	return dir, true, nil
}

type localSpoolSnapshot struct {
	rows       []traceRow
	writeLost  bool
	incomplete int
}

// loadLocalSpoolTraces reads all regular wrap-*.jsonl files in spoolDir using
// the same strict line-length and JSON contract as harbor sync.
func loadLocalSpoolTraces(spoolDir string) (localSpoolSnapshot, error) {
	var snap localSpoolSnapshot
	entries, err := os.ReadDir(spoolDir)
	if os.IsNotExist(err) {
		return snap, nil
	}
	if err != nil {
		return snap, err
	}
	for _, entry := range entries {
		if entry.Name() == wrap.SpoolWriteFailureMarker {
			snap.writeLost = true
		}
	}
	seen := map[string][]byte{}
	for _, entry := range entries {
		name := entry.Name()
		if !isSpoolRecord(name) {
			continue
		}
		if !entry.Type().IsRegular() {
			return snap, fmt.Errorf("spool %s is not a regular file", name)
		}
		if err := readLocalSpoolFile(filepath.Join(spoolDir, name), &snap, seen); err != nil {
			return snap, fmt.Errorf("%s: %w", name, err)
		}
	}
	sort.Slice(snap.rows, func(i, j int) bool {
		if !snap.rows[i].CreatedAt.Equal(snap.rows[j].CreatedAt) {
			return snap.rows[i].CreatedAt.Before(snap.rows[j].CreatedAt)
		}
		return snap.rows[i].ID < snap.rows[j].ID
	})
	return snap, nil
}

func readLocalSpoolFile(path string, snap *localSpoolSnapshot, seen map[string][]byte) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular spool")
	}
	// Snapshot length so an active harbor-wrap writer's incomplete final line
	// is deferred cleanly rather than breaking local reads.
	reader := bufio.NewReaderSize(io.NewSectionReader(file, 0, info.Size()), syncMaxLine+1)
	var offset int64
	for {
		line, readErr := reader.ReadSlice('\n')
		if readErr == io.EOF {
			if len(line) > 0 {
				snap.incomplete++
			}
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("read spool line (maximum %d bytes): %w", syncMaxLine, readErr)
		}
		if len(line) > syncMaxLine {
			return fmt.Errorf("spool line exceeds %d bytes", syncMaxLine)
		}
		event, err := decodeSyncEvent(line, offset)
		if err != nil {
			return err
		}
		row := wrapEventToTraceRow(event)
		encoded := mustMarshal(row)
		if prev, exists := seen[row.ID]; exists {
			if !bytes.Equal(prev, encoded) {
				return fmt.Errorf("conflicting duplicate trace id %s", row.ID)
			}
		} else {
			seen[row.ID] = encoded
			snap.rows = append(snap.rows, row)
		}
		offset += int64(len(line))
	}
}

func wrapEventToTraceRow(event wrap.Event) traceRow {
	outcome := event.Outcome
	if event.Decision == "denied" && outcome == "" {
		outcome = "denied"
	}
	return traceRow{
		Source:     coalesce(event.Source, "wrap"),
		Outcome:    outcome,
		ToolName:   event.Capability,
		ID:         event.ID,
		CallerID:   event.CallerID,
		TargetID:   event.TargetID,
		RouteKey:   event.Method,
		Decision:   event.Decision,
		Reason:     event.Reason,
		ArgsDigest: event.ArgsDigest,
		RiskFlags:  event.RiskFlags,
		RuleRef:    event.RuleRef,
		CreatedAt:  event.CreatedAt.UTC(),
	}
}

func warnLocalSpoolHealth(stderr io.Writer, snap localSpoolSnapshot, warnedDegraded *bool, reportIncomplete bool) {
	if snap.writeLost && !*warnedDegraded {
		fmt.Fprintln(stderr, "warning: local audit spool is degraded (previous write failed; records may be missing)")
		*warnedDegraded = true
	}
	if reportIncomplete && snap.incomplete > 0 {
		fmt.Fprintf(stderr, "note: deferred %d incomplete trailing spool file(s)\n", snap.incomplete)
	}
}

func filterLocalAuditRows(rows []traceRow, highRisk bool, limit int) []traceRow {
	filtered := rows
	if highRisk {
		filtered = make([]traceRow, 0, len(rows))
		for _, row := range rows {
			if len(row.RiskFlags) > 0 {
				filtered = append(filtered, row)
			}
		}
	}
	if limit > 0 && len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}
	return filtered
}
