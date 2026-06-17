package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// reasonixSessionIDRe matches Reasonix session IDs.
// Format: YYYYMMDD-HHMMSS.nanoseconds-model-name
// Examples:
//
//	20260617-081849.643965200-deepseek-v4-pro
//	20260612-104235.267202400-xopqwen36v35b + planner deepseek-v4-pro
var reasonixSessionIDRe = regexp.MustCompile(
	`^\d{8}-\d{6}\.\d+`,
)

// IsReasonixSessionID reports whether an ID matches the
// Reasonix session ID pattern (timestamp-based).
func IsReasonixSessionID(id string) bool {
	return reasonixSessionIDRe.MatchString(id)
}

// IsReasonixSubagentID reports whether an ID matches the
// Reasonix subagent pattern: sa_<timestamp>_<hash>
func IsReasonixSubagentID(id string) bool {
	return strings.HasPrefix(id, "sa_")
}

// DiscoverReasonixSessions scans a Reasonix directory root
// (either projects/ or sessions/) and returns all discovered
// session .jsonl files.
//
// Project layout:
//
//	projects/<encoded-project>/sessions/<session-id>/<session-id>.jsonl
//	projects/<encoded-project>/sessions/subagents/sa_<...>.jsonl
//
// Global layout:
//
//	sessions/<session-id>.jsonl
//	sessions/subagents/sa_<...>.jsonl
func DiscoverReasonixSessions(root string) []DiscoveredFile {
	if root == "" {
		return nil
	}

	var files []DiscoveredFile

	// Detect root type: projects/ or sessions/
	base := filepath.Base(root)
	if base == "projects" {
		files = discoverReasonixProjectSessions(root)
	} else if base == "sessions" {
		files = discoverReasonixGlobalSessions(root)
	} else {
		// Try both layouts
		files = append(files, discoverReasonixProjectSessions(root)...)
		files = append(files, discoverReasonixGlobalSessions(root)...)
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
	return files
}

// discoverReasonixProjectSessions scans a projects/ directory.
// Each project has a sessions/ subdirectory containing:
//
//	<session-id>.jsonl          # Main session transcript
//	<session-id>.jsonl.meta     # Metadata sidecar
//	<session-id>.ckpt/          # Checkpoint directory (ignored)
func discoverReasonixProjectSessions(projectsDir string) []DiscoveredFile {
	projects, err := os.ReadDir(projectsDir)
	if err != nil {
		return nil
	}

	var files []DiscoveredFile
	for _, projEntry := range projects {
		if !projEntry.IsDir() {
			continue
		}
		project := projEntry.Name()
		sessionsDir := filepath.Join(projectsDir, project, "sessions")
		entries, err := os.ReadDir(sessionsDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			// Skip hidden files, directories (.ckpt, .trash), and junk
			if entry.IsDir() {
				// Subagents directory
				if name == "subagents" {
					subagentsDir := filepath.Join(sessionsDir, "subagents")
					subFiles := discoverReasonixSubagents(subagentsDir, project)
					files = append(files, subFiles...)
				}
				continue
			}
			if strings.HasPrefix(name, ".") {
				continue
			}
			if !strings.HasSuffix(name, ".jsonl") {
				continue
			}
			// Skip meta and telemetry sidecars
			if strings.HasSuffix(name, ".meta.json") ||
				strings.HasSuffix(name, ".telemetry.json") {
				continue
			}
			stem := strings.TrimSuffix(name, ".jsonl")
			if !IsReasonixSessionID(stem) {
				continue
			}
			files = append(files, DiscoveredFile{
				Path:    filepath.Join(sessionsDir, name),
				Project: project,
				Agent:   AgentReasonix,
			})
		}
	}
	return files
}

// discoverReasonixGlobalSessions scans a top-level sessions/ directory.
// Files are stored flat: <session-id>.jsonl
func discoverReasonixGlobalSessions(sessionsDir string) []DiscoveredFile {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return nil
	}

	var files []DiscoveredFile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		// Skip meta and telemetry sidecars
		if strings.HasSuffix(name, ".meta.json") ||
			strings.HasSuffix(name, ".telemetry.json") {
			continue
		}
		stem := strings.TrimSuffix(name, ".jsonl")
		if !IsReasonixSessionID(stem) {
			continue
		}
		files = append(files, DiscoveredFile{
			Path:  filepath.Join(sessionsDir, name),
			Agent: AgentReasonix,
		})
	}

	// Scan global subagents
	subagentsDir := filepath.Join(sessionsDir, "subagents")
	subFiles := discoverReasonixSubagents(subagentsDir, "")
	files = append(files, subFiles...)

	return files
}

// discoverReasonixSubagents scans a subagents directory for
// sa_<timestamp>_<hash>.jsonl files.
func discoverReasonixSubagents(subagentsDir, project string) []DiscoveredFile {
	entries, err := os.ReadDir(subagentsDir)
	if err != nil {
		return nil
	}

	var files []DiscoveredFile
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".jsonl") {
			continue
		}
		if strings.HasSuffix(name, ".meta.json") ||
			strings.HasSuffix(name, ".telemetry.json") {
			continue
		}
		stem := strings.TrimSuffix(name, ".jsonl")
		if !IsReasonixSubagentID(stem) {
			continue
		}
		files = append(files, DiscoveredFile{
			Path:    filepath.Join(subagentsDir, name),
			Project: project,
			Agent:   AgentReasonix,
		})
	}
	return files
}

// FindReasonixSourceFile locates a Reasonix session source file
// given a root directory and raw session ID (without "reasonix:" prefix).
//
// The raw ID format for main sessions is just the timestamp-based ID.
// For subagents: "<session-id>:subagent:<sa-id>"
func FindReasonixSourceFile(root, rawID string) string {
	if root == "" {
		return ""
	}
	rawID = strings.TrimPrefix(rawID, "reasonix:")
	sessionID, subagentID, hasSubagent := strings.Cut(rawID, ":subagent:")

	if !IsReasonixSessionID(sessionID) {
		return ""
	}
	if hasSubagent && !IsReasonixSubagentID(subagentID) {
		return ""
	}

	base := filepath.Base(root)

	// For global sessions root
	if base == "sessions" {
		if hasSubagent {
			candidate := filepath.Join(root, "subagents", subagentID+".jsonl")
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		} else {
			candidate := filepath.Join(root, sessionID+".jsonl")
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
		return ""
	}

	// For projects root (or unknown: try project layout with flat sessions)
	projects, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, projEntry := range projects {
		if !projEntry.IsDir() {
			continue
		}
		sessionsDir := filepath.Join(root, projEntry.Name(), "sessions")
		if hasSubagent {
			candidate := filepath.Join(sessionsDir, "subagents", subagentID+".jsonl")
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		} else {
			// Flat layout: sessions/<id>.jsonl
			candidate := filepath.Join(sessionsDir, sessionID+".jsonl")
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}

	// Try global sessions as fallback
	if base != "sessions" {
		return FindReasonixSourceFile(
			filepath.Join(filepath.Dir(root), "sessions"), rawID,
		)
	}
	return ""
}

// ParseReasonixSession parses a Reasonix JSONL session file.
//
// The JSONL format uses role/content/tool_calls (similar to
// Claude Code / OpenAI format):
//
//	{"role":"system","content":"..."}
//	{"role":"user","content":"..."}
//	{"role":"assistant","content":"...","reasoning_content":"...","tool_calls":[...]}
func ParseReasonixSession(path, project, machine string) (*ParsedSession, []ParsedMessage, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, fmt.Errorf("stat %s: %w", path, err)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	if project == "" {
		project = reasonixProjectFromPath(path)
	}

	sessionID, parentID, isSubagent := reasonixIDs(path)

	// Read meta file once for model info
	_, _, metaModel := reasonixReadMeta(path)

	var (
		messages      []ParsedMessage
		ordinal       int
		startedAt     time.Time
		endedAt       time.Time
		firstMsg      string
		cwd           string
		realUserCount int
		malformed     int
	)

	lr := newLineReader(f, maxLineSize)
	for {
		line, ok := lr.next()
		if !ok {
			break
		}
		if !gjson.Valid(line) {
			malformed++
			continue
		}

		root := gjson.Parse(line)
		role := root.Get("role").Str

		switch role {
		case "system":
			// Extracted cwd if possible from first system message
			if cwd == "" {
				if c := root.Get("cwd").Str; c != "" {
					cwd = c
				}
			}
		case "user":
			content := root.Get("content").Str
			if strings.TrimSpace(content) == "" {
				continue
			}
			if firstMsg == "" {
				firstMsg = truncate(strings.ReplaceAll(content, "\n", " "), 300)
			}
			messages = append(messages, ParsedMessage{
				Ordinal:       ordinal,
				Role:          RoleUser,
				Content:       content,
				Timestamp:     startedAt,
				ContentLength: len(content),
			})
			ordinal++
			realUserCount++
		case "tool":
			// Reasonix tool results: {"role":"tool","content":"...","tool_call_id":"...","name":"..."}
			callID := root.Get("tool_call_id").Str
			_ = root.Get("name").Str // toolName — reserved for future use
			output := root.Get("content").Str
			if callID == "" {
				continue
			}
			contentLen := len(output)
			messages = append(messages, ParsedMessage{
				Ordinal:       ordinal,
				Role:          RoleUser,
				Timestamp:     startedAt,
				ContentLength: contentLen,
				Content:       output,
				ToolResults: []ParsedToolResult{{
					ToolUseID:     callID,
					ContentLength: contentLen,
					ContentRaw:    reasonixToolResultRaw(output),
				}},
			})
			ordinal++
		case "assistant":
			content := root.Get("content").Str

			// Extract thinking/reasoning content
			reasoning := root.Get("reasoning_content").Str
			thinkingText := ""
			if reasoning != "" {
				thinkingText = reasoning
			}

			msg := ParsedMessage{
				Ordinal:       ordinal,
				Role:          RoleAssistant,
				Content:       content,
				ThinkingText:  thinkingText,
				Timestamp:     startedAt,
				ContentLength: len(content),
			}
			if thinkingText != "" {
				msg.HasThinking = true
			}

			// Parse tool calls
			toolCalls := root.Get("tool_calls")
			var parsedCalls []ParsedToolCall
			if toolCalls.IsArray() {
				toolCalls.ForEach(func(_, tc gjson.Result) bool {
					name := tc.Get("name").Str
					callID := tc.Get("id").Str
					if name == "" || callID == "" {
						return true
					}
					parsedCalls = append(parsedCalls, ParsedToolCall{
						ToolUseID: callID,
						ToolName:  name,
						Category:  NormalizeToolCategory(name),
						InputJSON: tc.Get("arguments").Raw,
					})
					return true
				})
			}
			if len(parsedCalls) > 0 {
				msg.HasToolUse = true
				msg.ToolCalls = parsedCalls
			}

			// Apply model from meta file
			if metaModel != "" && msg.Model == "" {
				msg.Model = metaModel
			}

			messages = append(messages, msg)
			ordinal++
		}
	}

	if err := lr.Err(); err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", path, err)
	}

	if len(messages) == 0 {
		return nil, nil, nil
	}

	// Try to read meta file for session timestamps
	startedAt, endedAt = reasonixReadMetaTimestamps(path)

	sess := &ParsedSession{
		ID:               sessionID,
		Project:          project,
		Machine:          machine,
		Agent:            AgentReasonix,
		ParentSessionID:  parentID,
		RelationshipType: reasonixRelType(isSubagent),
		Cwd:              cwd,
		MalformedLines:   malformed,
		FirstMessage:     firstMsg,
		StartedAt:        startedAt,
		EndedAt:          endedAt,
		MessageCount:     len(messages),
		UserMessageCount: realUserCount,
		File: FileInfo{
			Path:  path,
			Size:  info.Size(),
			Mtime: info.ModTime().UnixNano(),
		},
	}
	accumulateMessageTokenUsage(sess, messages)
	return sess, messages, nil
}

// reasonixIDs constructs the session ID and optional parent ID
// from the file path.
//
// Main session path: .../sessions/<id>/<id>.jsonl
// Subagent path:     .../subagents/sa_<...>.jsonl
func reasonixIDs(path string) (sessionID, parentID string, isSubagent bool) {
	dir := filepath.Dir(path)
	base := filepath.Base(path)
	stem := strings.TrimSuffix(base, ".jsonl")

	if filepath.Base(dir) == "subagents" {
		// Subagent: find parent session ID from path
		// .../sessions/<parent-id>/subagents/sa_<...>.jsonl
		parentDir := filepath.Dir(dir)
		parentID = "reasonix:" + filepath.Base(parentDir)
		return parentID + ":subagent:" + stem, parentID, true
	}

	// Main session
	return "reasonix:" + stem, "", false
}

// reasonixProjectFromPath extracts the project name from the file path.
// For project sessions: .../projects/<encoded-project>/sessions/<id>/<id>.jsonl
// For global sessions: empty string
func reasonixProjectFromPath(path string) string {
	// Walk up to find "projects" or "sessions" parent
	dir := filepath.Clean(path)
	for {
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		grandparent := filepath.Dir(parent)
		if filepath.Base(grandparent) == "projects" {
			return filepath.Base(parent)
		}
		if filepath.Base(parent) == "projects" {
			// We're at projects/<project>/sessions/...
			return filepath.Base(dir)
		}
		dir = parent
	}
}

// reasonixRelType returns the relationship type for a session.
func reasonixRelType(isSubagent bool) RelationshipType {
	if isSubagent {
		return RelSubagent
	}
	return RelNone
}

// reasonixReadMeta reads the .jsonl.meta sidecar file
// and extracts timestamps and model info.
func reasonixReadMeta(jsonlPath string) (startedAt, endedAt time.Time, model string) {
	metaPath := jsonlPath + ".meta"
	data, err := os.ReadFile(metaPath)
	if err != nil {
		return time.Time{}, time.Time{}, ""
	}

	createdAt := gjson.GetBytes(data, "created_at").Str
	updatedAt := gjson.GetBytes(data, "updated_at").Str

	if createdAt != "" {
		if t, err := time.Parse(time.RFC3339Nano, createdAt); err == nil {
			startedAt = t
		}
	}
	if updatedAt != "" {
		if t, err := time.Parse(time.RFC3339Nano, updatedAt); err == nil {
			endedAt = t
		}
	}

	// Extract model: "model": "deepseek/deepseek-v4-pro"
	if m := gjson.GetBytes(data, "model").Str; m != "" {
		// Strip provider prefix: "deepseek/deepseek-v4-pro" -> "deepseek-v4-pro"
		if idx := strings.LastIndex(m, "/"); idx >= 0 {
			m = m[idx+1:]
		}
		model = m
	}

	return
}

// reasonixToolResultRaw encodes a tool result string for storage.
func reasonixToolResultRaw(output string) string {
	quoted, _ := json.Marshal(output)
	return string(quoted)
}

// reasonixReadMetaTimestamps reads the .jsonl.meta sidecar file
// and extracts created_at / updated_at timestamps.
func reasonixReadMetaTimestamps(jsonlPath string) (time.Time, time.Time) {
	startedAt, endedAt, _ := reasonixReadMeta(jsonlPath)
	return startedAt, endedAt
}

// reasonixUsageFields extracts token usage from a message line.
// Reasonix may store usage as:
//
//	"usage": {"prompt_tokens": N, "completion_tokens": M, ...}
//
// This is a simplified version; full implementation would parse
// the usage object similar to applyWorkBuddyUsage.
func reasonixUsageFields(root gjson.Result) gjson.Result {
	usage := root.Get("usage")
	if !usage.Exists() {
		return gjson.Result{}
	}
	return usage
}

// reasonixApplyUsage extracts token usage from the message root.
func reasonixApplyUsage(msg *ParsedMessage, root gjson.Result) {
	usage := root.Get("usage")
	if !usage.Exists() {
		return
	}

	inputField := firstExisting(usage, "input_tokens", "prompt_tokens", "inputTokens")
	outputField := firstExisting(usage, "output_tokens", "completion_tokens", "outputTokens")
	cacheReadField := firstExisting(usage, "cache_read_input_tokens", "cacheReadInputTokens", "prompt_tokens_details.cached_tokens")
	cacheCreateField := firstExisting(usage, "cache_creation_input_tokens", "cacheCreationInputTokens")
	reasoningField := firstExisting(usage, "reasoning_tokens", "reasoningTokens", "completion_tokens_details.reasoning_tokens")

	if !inputField.Exists() && !outputField.Exists() {
		return
	}

	input := int(inputField.Int())
	output := int(outputField.Int())
	cacheRead := int(cacheReadField.Int())
	cacheCreate := int(cacheCreateField.Int())
	reasoning := int(reasoningField.Int())
	if usage.Get("prompt_tokens").Exists() {
		input = max(input-cacheRead, 0)
	}
	normalized := map[string]int{}
	if inputField.Exists() {
		normalized["input_tokens"] = input
	}
	if outputField.Exists() {
		normalized["output_tokens"] = output
	}
	if cacheReadField.Exists() {
		normalized["cache_read_input_tokens"] = cacheRead
	}
	if cacheCreateField.Exists() {
		normalized["cache_creation_input_tokens"] = cacheCreate
	}
	if reasoningField.Exists() {
		normalized["reasoning_tokens"] = reasoning
	}
	j, err := json.Marshal(normalized)
	if err != nil {
		return
	}
	msg.TokenUsage = j
	msg.OutputTokens = output
	msg.HasOutputTokens = outputField.Exists()
	msg.ContextTokens = input + cacheRead + cacheCreate
	msg.HasContextTokens = inputField.Exists() || cacheReadField.Exists() || cacheCreateField.Exists()
}
