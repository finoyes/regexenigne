package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"regexengine"
)

type MatchRequest struct {
	Pattern string `json:"pattern"`
	Input   string `json:"input"`
	Action  string `json:"action"`
	Replace string `json:"replace"`
}

type MatchResponse struct {
	Success     bool     `json:"success"`
	Error       string   `json:"error,omitempty"`
	Match       bool     `json:"match,omitempty"`
	Matches     []string `json:"matches,omitempty"`
	Result      string   `json:"result,omitempty"`
	SplitResult []string `json:"splitResult,omitempty"`
	FindResult  string   `json:"findResult,omitempty"`
	FindStart   int      `json:"findStart,omitempty"`
	FindEnd     int      `json:"findEnd,omitempty"`
}

func main() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/api/regex", handleRegex)

	fmt.Println("=== Regex Engine GUI ===")
	fmt.Println("Starting server at http://localhost:8080")
	fmt.Println("Open your browser and navigate to http://localhost:8080")
	fmt.Println("Press Ctrl+C to stop the server")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(htmlTemplate))
	tmpl.Execute(w, nil)
}

func handleRegex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		json.NewEncoder(w).Encode(MatchResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	var req MatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(MatchResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	re, err := regexengine.Compile(req.Pattern)
	if err != nil {
		json.NewEncoder(w).Encode(MatchResponse{
			Success: false,
			Error:   "Pattern error: " + err.Error(),
		})
		return
	}

	var resp MatchResponse
	resp.Success = true

	switch req.Action {
	case "match":
		resp.Match = re.Match(req.Input)
	case "matchPartial":
		resp.Match = re.MatchPartial(req.Input)
	case "find":
		match, found := re.Find(req.Input)
		if found {
			start, end, _ := re.FindIndex(req.Input)
			resp.FindResult = match
			resp.FindStart = start
			resp.FindEnd = end
			resp.Match = true
		} else {
			resp.Match = false
		}
	case "findAll":
		resp.Matches = re.FindAll(req.Input)
		resp.Match = len(resp.Matches) > 0
	case "replace":
		resp.Result = re.Replace(req.Input, req.Replace)
	case "split":
		resp.SplitResult = re.Split(req.Input)
	default:
		resp.Match = re.Match(req.Input)
	}

	json.NewEncoder(w).Encode(resp)
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Regex Engine - Go</title>
    <style>
        * {
            box-sizing: border-box;
            margin: 0;
            padding: 0;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            min-height: 100vh;
            color: #e4e4e4;
            padding: 20px;
        }
        
        .container {
            max-width: 900px;
            margin: 0 auto;
        }
        
        h1 {
            text-align: center;
            margin-bottom: 10px;
            color: #00d4ff;
            font-size: 2.5rem;
        }
        
        .subtitle {
            text-align: center;
            color: #888;
            margin-bottom: 30px;
        }
        
        .card {
            background: rgba(255, 255, 255, 0.05);
            border-radius: 12px;
            padding: 25px;
            margin-bottom: 20px;
            border: 1px solid rgba(255, 255, 255, 0.1);
        }
        
        .input-group {
            margin-bottom: 20px;
        }
        
        label {
            display: block;
            margin-bottom: 8px;
            color: #00d4ff;
            font-weight: 500;
        }
        
        input[type="text"], textarea {
            width: 100%;
            padding: 12px 15px;
            border: 2px solid rgba(255, 255, 255, 0.1);
            border-radius: 8px;
            background: rgba(0, 0, 0, 0.3);
            color: #fff;
            font-size: 16px;
            font-family: 'Consolas', 'Monaco', monospace;
            transition: border-color 0.3s;
        }
        
        input[type="text"]:focus, textarea:focus {
            outline: none;
            border-color: #00d4ff;
        }
        
        textarea {
            min-height: 100px;
            resize: vertical;
        }
        
        .action-group {
            display: flex;
            flex-wrap: wrap;
            gap: 10px;
            margin-bottom: 20px;
        }
        
        .action-btn {
            padding: 10px 20px;
            border: none;
            border-radius: 6px;
            cursor: pointer;
            font-size: 14px;
            font-weight: 500;
            transition: all 0.3s;
            background: rgba(255, 255, 255, 0.1);
            color: #fff;
        }
        
        .action-btn:hover {
            background: rgba(255, 255, 255, 0.2);
        }
        
        .action-btn.active {
            background: #00d4ff;
            color: #1a1a2e;
        }
        
        .run-btn {
            width: 100%;
            padding: 15px;
            border: none;
            border-radius: 8px;
            background: linear-gradient(135deg, #00d4ff, #0099cc);
            color: #1a1a2e;
            font-size: 18px;
            font-weight: 600;
            cursor: pointer;
            transition: transform 0.2s, box-shadow 0.2s;
        }
        
        .run-btn:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 20px rgba(0, 212, 255, 0.4);
        }
        
        .result-card {
            background: rgba(0, 0, 0, 0.3);
        }
        
        .result-title {
            font-size: 1.2rem;
            margin-bottom: 15px;
            color: #00d4ff;
        }
        
        .result-content {
            font-family: 'Consolas', 'Monaco', monospace;
            padding: 15px;
            background: rgba(0, 0, 0, 0.3);
            border-radius: 8px;
            min-height: 60px;
            white-space: pre-wrap;
            word-break: break-all;
        }
        
        .match-true {
            color: #00ff88;
        }
        
        .match-false {
            color: #ff4444;
        }
        
        .error {
            color: #ff4444;
            background: rgba(255, 68, 68, 0.1);
            padding: 10px;
            border-radius: 6px;
        }
        
        .highlight {
            background: rgba(0, 212, 255, 0.3);
            padding: 2px 0;
            border-radius: 2px;
        }
        
        .matches-list {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
        }
        
        .match-item {
            background: rgba(0, 255, 136, 0.2);
            color: #00ff88;
            padding: 5px 12px;
            border-radius: 4px;
            font-family: monospace;
        }
        
        .split-item {
            background: rgba(0, 212, 255, 0.2);
            color: #00d4ff;
            padding: 5px 12px;
            border-radius: 4px;
            font-family: monospace;
        }
        
        .replace-row {
            display: none;
        }
        
        .replace-row.visible {
            display: block;
        }
        
        .help-section {
            margin-top: 30px;
        }
        
        .help-title {
            font-size: 1.1rem;
            margin-bottom: 15px;
            color: #888;
        }
        
        .help-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
            gap: 10px;
        }
        
        .help-item {
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 8px 12px;
            background: rgba(255, 255, 255, 0.05);
            border-radius: 6px;
        }
        
        .help-pattern {
            font-family: monospace;
            color: #00d4ff;
            min-width: 60px;
        }
        
        .help-desc {
            color: #888;
            font-size: 13px;
        }
        
        .loading {
            opacity: 0.7;
            pointer-events: none;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🔍 Regex Engine</h1>
        <p class="subtitle">Built with Go - Thompson NFA Implementation</p>
        
        <div class="card">
            <div class="input-group">
                <label for="pattern">Pattern</label>
                <input type="text" id="pattern" placeholder="Enter regex pattern, e.g., [a-z]+@[a-z]+\.[a-z]+" value="[0-9]+">
            </div>
            
            <div class="input-group">
                <label for="input">Test String</label>
                <textarea id="input" placeholder="Enter text to match against">Order 123 has 45 items at $99</textarea>
            </div>
            
            <div class="input-group replace-row" id="replaceRow">
                <label for="replace">Replacement</label>
                <input type="text" id="replace" placeholder="Replacement text" value="X">
            </div>
            
            <div class="input-group">
                <label>Action</label>
                <div class="action-group">
                    <button class="action-btn active" data-action="match">Match (Full)</button>
                    <button class="action-btn" data-action="matchPartial">Match (Partial)</button>
                    <button class="action-btn" data-action="find">Find First</button>
                    <button class="action-btn" data-action="findAll">Find All</button>
                    <button class="action-btn" data-action="replace">Replace</button>
                    <button class="action-btn" data-action="split">Split</button>
                </div>
            </div>
            
            <button class="run-btn" onclick="runRegex()">Run Regex</button>
        </div>
        
        <div class="card result-card">
            <div class="result-title">Result</div>
            <div class="result-content" id="result">Click "Run Regex" to see results...</div>
        </div>
        
        <div class="help-section">
            <div class="help-title">Supported Syntax</div>
            <div class="help-grid">
                <div class="help-item">
                    <span class="help-pattern">.</span>
                    <span class="help-desc">Any character</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">*</span>
                    <span class="help-desc">Zero or more</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">+</span>
                    <span class="help-desc">One or more</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">?</span>
                    <span class="help-desc">Zero or one</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">|</span>
                    <span class="help-desc">Alternation</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">()</span>
                    <span class="help-desc">Grouping</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">[abc]</span>
                    <span class="help-desc">Character class</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">[a-z]</span>
                    <span class="help-desc">Range</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">[^abc]</span>
                    <span class="help-desc">Negated class</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">^</span>
                    <span class="help-desc">Start anchor</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">$</span>
                    <span class="help-desc">End anchor</span>
                </div>
                <div class="help-item">
                    <span class="help-pattern">\.</span>
                    <span class="help-desc">Escape special</span>
                </div>
            </div>
        </div>
    </div>
    
    <script>
        let currentAction = 'match';
        
        document.querySelectorAll('.action-btn').forEach(btn => {
            btn.addEventListener('click', function() {
                document.querySelectorAll('.action-btn').forEach(b => b.classList.remove('active'));
                this.classList.add('active');
                currentAction = this.dataset.action;
                
                const replaceRow = document.getElementById('replaceRow');
                if (currentAction === 'replace') {
                    replaceRow.classList.add('visible');
                } else {
                    replaceRow.classList.remove('visible');
                }
            });
        });
        
        // Run on Enter key
        document.getElementById('pattern').addEventListener('keypress', function(e) {
            if (e.key === 'Enter') runRegex();
        });
        
        async function runRegex() {
            const pattern = document.getElementById('pattern').value;
            const input = document.getElementById('input').value;
            const replace = document.getElementById('replace').value;
            const resultDiv = document.getElementById('result');
            
            resultDiv.innerHTML = 'Processing...';
            resultDiv.className = 'result-content';
            
            try {
                const response = await fetch('/api/regex', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({
                        pattern: pattern,
                        input: input,
                        action: currentAction,
                        replace: replace
                    })
                });
                
                const data = await response.json();
                
                if (!data.success) {
                    resultDiv.innerHTML = '<div class="error">❌ ' + escapeHtml(data.error) + '</div>';
                    return;
                }
                
                let html = '';
                
                switch (currentAction) {
                    case 'match':
                    case 'matchPartial':
                        const matchType = currentAction === 'match' ? 'Full' : 'Partial';
                        if (data.match) {
                            html = '<span class="match-true">✅ ' + matchType + ' Match: TRUE</span>';
                        } else {
                            html = '<span class="match-false">❌ ' + matchType + ' Match: FALSE</span>';
                        }
                        break;
                        
                    case 'find':
                        if (data.match) {
                            html = '<span class="match-true">✅ Found: "' + escapeHtml(data.findResult) + '"</span>\n';
                            html += 'Position: ' + data.findStart + ' to ' + data.findEnd + '\n\n';
                            html += 'Highlighted:\n' + highlightMatch(input, data.findStart, data.findEnd);
                        } else {
                            html = '<span class="match-false">❌ No match found</span>';
                        }
                        break;
                        
                    case 'findAll':
                        if (data.matches && data.matches.length > 0) {
                            html = '<span class="match-true">✅ Found ' + data.matches.length + ' match(es):</span>\n\n';
                            html += '<div class="matches-list">';
                            data.matches.forEach(m => {
                                html += '<span class="match-item">' + escapeHtml(m) + '</span>';
                            });
                            html += '</div>';
                        } else {
                            html = '<span class="match-false">❌ No matches found</span>';
                        }
                        break;
                        
                    case 'replace':
                        html = '<span class="match-true">✅ Replace Result:</span>\n\n';
                        html += '<strong>Original:</strong>\n' + escapeHtml(input) + '\n\n';
                        html += '<strong>Result:</strong>\n' + escapeHtml(data.result);
                        break;
                        
                    case 'split':
                        if (data.splitResult && data.splitResult.length > 0) {
                            html = '<span class="match-true">✅ Split into ' + data.splitResult.length + ' part(s):</span>\n\n';
                            html += '<div class="matches-list">';
                            data.splitResult.forEach((s, i) => {
                                html += '<span class="split-item">[' + i + '] ' + escapeHtml(s) + '</span>';
                            });
                            html += '</div>';
                        } else {
                            html = '<span class="match-false">No splits made</span>';
                        }
                        break;
                }
                
                resultDiv.innerHTML = html;
                
            } catch (err) {
                resultDiv.innerHTML = '<div class="error">❌ Request failed: ' + escapeHtml(err.message) + '</div>';
            }
        }
        
        function escapeHtml(text) {
            if (!text) return '';
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }
        
        function highlightMatch(text, start, end) {
            const before = escapeHtml(text.substring(0, start));
            const match = escapeHtml(text.substring(start, end));
            const after = escapeHtml(text.substring(end));
            return before + '<span class="highlight">' + match + '</span>' + after;
        }
    </script>
</body>
</html>`
