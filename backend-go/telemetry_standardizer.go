package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Standard Omni-Workspace Telemetry Stubs
const pythonLogStub = `
import logging
# Omni-Workspace Standard Telemetry
logger = logging.getLogger(__name__)
logger.setLevel(logging.INFO)
if not logger.handlers:
    handler = logging.StreamHandler()
    formatter = logging.Formatter('%(asctime)s - [OMNI] - %(name)s - %(levelname)s - %(message)s')
    handler.setFormatter(formatter)
    logger.addHandler(handler)
`

const nodejsLogStub = `
// Omni-Workspace Standard Telemetry
const omniLogger = {
    info: (msg) => console.log(` + "`" + `[${new Date().toISOString()}] - [OMNI] - INFO - ${msg}` + "`" + `),
    error: (msg) => console.error(` + "`" + `[${new Date().toISOString()}] - [OMNI] - ERROR - ${msg}` + "`" + `)
};
`

type TelemetryReport struct {
	File    string `json:"file"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type TelemetryRequest struct {
	TargetDir string `json:"target_dir"`
}

func detectLanguage(filePath string) string {
	if strings.HasSuffix(filePath, ".py") {
		return "python"
	}
	if strings.HasSuffix(filePath, ".js") || strings.HasSuffix(filePath, ".ts") {
		return "nodejs"
	}
	return "unknown"
}

func checkFileForTelemetry(filePath string) bool {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false
	}
	return strings.Contains(string(content), "[OMNI]")
}

func standardizeFile(filePath string) (bool, string) {
	if checkFileForTelemetry(filePath) {
		return false, "Telemetry already present"
	}

	lang := detectLanguage(filePath)
	var stub string

	switch lang {
	case "python":
		stub = pythonLogStub
	case "nodejs":
		stub = nodejsLogStub
	default:
		return false, "Unsupported language for " + filePath
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, "Error reading file: " + err.Error()
	}

	newContent := stub + "\n" + string(content)

	err = os.WriteFile(filePath, []byte(newContent), 0644)
	if err != nil {
		return false, "Error writing to file: " + err.Error()
	}

	return true, "Telemetry injected successfully"
}

func scanAndStandardize(targetDir string) []TelemetryReport {
	results := []TelemetryReport{}

	_ = filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "node_modules" || name == "venv" || name == ".venv" || name == "__pycache__" || name == "target" || name == "build" || name == "dist" || name == ".next" || name == "coverage" {
				return filepath.SkipDir
			}
			return nil
		}

		lang := detectLanguage(path)
		if lang != "unknown" {
			success, msg := standardizeFile(path)
			results = append(results, TelemetryReport{
				File:    path,
				Success: success,
				Message: msg,
			})
		}
		return nil
	})

	return results
}

func telemetryStandardizerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TelemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	base, _ := filepath.Abs("..")
	joined := base
	if req.TargetDir != "" {
		joined = filepath.Join(base, req.TargetDir)
	}
	rel, err := filepath.Rel(base, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		http.Error(w, "target_dir escapes workspace", http.StatusBadRequest)
		return
	}
	req.TargetDir = joined

	reports := scanAndStandardize(req.TargetDir)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reports)
}
