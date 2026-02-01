package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/briandowns/spinner"
	"github.com/fatih/color"
)


var (
	cBlue   = color.New(color.FgCyan).SprintFunc()
	cGreen  = color.New(color.FgGreen).SprintFunc()
	cRed    = color.New(color.FgRed).SprintFunc()
	cYellow = color.New(color.FgYellow).SprintFunc()
	cWhite  = color.New(color.FgWhite, color.Bold).SprintFunc()
	spin    *spinner.Spinner
)

func initUI() {
	spin = spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	spin.Suffix = " Initializing..."
	spin.Color("cyan")
}

func startTask(msg string) {
	spin.Suffix = fmt.Sprintf(" %s", msg)
	spin.Start()
}

func stopTask() {
	spin.Stop()
}

func logInfo(section, msg string) {
	fmt.Printf("%s %s %s\n", cBlue("["+section+"]"), cWhite("::"), msg)
}

func logSuccess(msg string) {
	fmt.Printf("%s %s\n", cGreen("✔ SUCCESS"), msg)
}

func logError(msg string) {
	if spin.Active() { spin.Stop() }
	fmt.Printf("\n%s %s\n", cRed("✖ ERROR"), msg)
	os.Exit(1)
}

// PARSER DEFINITIONS
var (
	reClientImport   = regexp.MustCompile(`(?s)client\s+import\s+\((.*?)\)`)
	reStandardImport = regexp.MustCompile(`(?s)import\s*\(([\s\S]*?)\)`)
	rePackage        = regexp.MustCompile(`package\s+\w+`)
	rePageFunction   = regexp.MustCompile(`func\s+(\w+)\s*\(\)\s*Page`)
	reServerFunc     = regexp.MustCompile(`server\s+func\s+(\w+)`)
	reGoStruct       = regexp.MustCompile(`type\s+(\w+)\s+struct\s+\{([\s\S]*?)\}`)
	reClientFuncSig  = regexp.MustCompile(`client\s+func\s+(\w+)\s*\((.*?)\)`)
	reGoJSX          = regexp.MustCompile(`<([A-Z]\w+)\s+data=\{(.*?)\}\s*/>`)
)

type ParsedFile struct {
	GoCode           string
	TSImports        []string
	TSFunctions      []string
	ServerActions    []string
	UserImports      []string
	TSInterfaces     []string
	EntryPoint       string
	ClientComponents []string
}

func goTypeToTS(t string) string {
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, "*") { return goTypeToTS(t[1:]) }
	if strings.HasPrefix(t, "[]") { return goTypeToTS(t[2:]) + "[]" }
	if strings.HasPrefix(t, "map[") { return "Record<string, any>" }
	if strings.HasPrefix(t, "chan") || strings.HasPrefix(t, "sync.") { return "any" }

	switch t {
	case "string": return "string"
	case "int", "float64", "int64", "uint", "uint64": return "number"
	case "bool": return "boolean"
	case "interface{}": return "any"
	case "time.Time": return "string"
	default: return t
	}
}

// PARSING ENGINE
func ParseTsgo(filename string) *ParsedFile {
	content, err := os.ReadFile(filename)
	if err != nil { logError(err.Error()) }
	rawStr := string(content)
	pf := &ParsedFile{}

	// STRUCTS -> INTERFACES
	structMatches := reGoStruct.FindAllStringSubmatch(rawStr, -1)
	for _, match := range structMatches {
		structName, body := match[1], match[2]
		tsIface := fmt.Sprintf("export interface %s {\n", structName)
		for _, line := range strings.Split(body, "\n") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && !strings.HasPrefix(parts[0], "//") {
				fName, fType := parts[0], parts[1]
				jsonTag := fName
				if len(parts) >= 3 && strings.Contains(parts[2], "json:") {
					jsonTag = strings.Split(strings.Split(parts[2], "\"")[1], ",")[0]
				}
				if jsonTag != "-" {
					tsIface += fmt.Sprintf("  %s: %s;\n", jsonTag, goTypeToTS(fType))
				}
			}
		}
		tsIface += "}\n"
		pf.TSInterfaces = append(pf.TSInterfaces, tsIface)
	}

	//  ENTRY POINT
	if match := rePageFunction.FindStringSubmatch(rawStr); len(match) > 1 {
		pf.EntryPoint = match[1]
	} else {
		if strings.Contains(rawStr, "func ChatApp() Page") { pf.EntryPoint = "ChatApp" }else if strings.Contains(rawStr, "func Dashboard() Page") { pf.EntryPoint = "Dashboard" }else if strings.Contains(rawStr, "func App() Page") { pf.EntryPoint = "App" }
	}

	// CLIENT IMPORTS
	rawStr = reClientImport.ReplaceAllStringFunc(rawStr, func(m string) string {
		inner := reClientImport.FindStringSubmatch(m)[1]
		reString := regexp.MustCompile(`"([^"]+)"`)
		matches := reString.FindAllStringSubmatch(inner, -1)
		
		for _, match := range matches {
			rawContent := match[1]
			cleanContent := strings.ReplaceAll(rawContent, "\n", " ")
			cleanContent = strings.Join(strings.Fields(cleanContent), " ")
			
			if !strings.HasPrefix(cleanContent, "import ") {
				if strings.Contains(cleanContent, "from") {
					pf.TSImports = append(pf.TSImports, "import "+cleanContent+";")
				} else if cleanContent == "react" {
					pf.TSImports = append(pf.TSImports, "import React from 'react';")
				} else {
					pf.TSImports = append(pf.TSImports, "import '"+cleanContent+"';")
				}
			} else {
				pf.TSImports = append(pf.TSImports, cleanContent+";")
			}
		}
		return ""
	})

	// STANDARD IMPORTS
	rawStr = reStandardImport.ReplaceAllStringFunc(rawStr, func(m string) string {
		inner := reStandardImport.FindStringSubmatch(m)[1]
		for _, line := range strings.Split(inner, "\n") {
			l := strings.TrimSpace(strings.Split(line, "//")[0])
			l = strings.Trim(l, "\"")
			if l != "" { pf.UserImports = append(pf.UserImports, "\""+l+"\"") }
		}
		return ""
	})
	
	rawStr = rePackage.ReplaceAllString(rawStr, "")

	// LINE PARSER
	scanner := bufio.NewScanner(strings.NewReader(rawStr))
	var goBuffer bytes.Buffer
	var tsBuffer bytes.Buffer
	
	inClientFunc := false
	braceCount := 0

	for scanner.Scan() {
		line := scanner.Text()
		trim := strings.TrimSpace(line)

		if strings.HasPrefix(trim, "package ") { continue }

		if strings.HasPrefix(trim, "server func") {
			if m := reServerFunc.FindStringSubmatch(trim); len(m) > 1 {
				pf.ServerActions = append(pf.ServerActions, m[1])
				line = strings.Replace(line, "server func", "func", 1)
			}
		}

		if strings.HasPrefix(trim, "client func") {
			if m := reClientFuncSig.FindStringSubmatch(line); len(m) > 1 {
				inClientFunc = true
				funcName := m[1]
				args := m[2]
				pf.ClientComponents = append(pf.ClientComponents, funcName)
				
				hasBrace := strings.Contains(line, "{")
				tsLine := fmt.Sprintf("export const %s = (%s) => ", funcName, args)
				if hasBrace { tsLine += "{" }
				
				tsBuffer.WriteString(tsLine + "\n")
				braceCount += strings.Count(line, "{") - strings.Count(line, "}")
				continue
			}
		}

		if inClientFunc {
			tsBuffer.WriteString(line + "\n")
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")
			if braceCount == 0 {
				inClientFunc = false
				pf.TSFunctions = append(pf.TSFunctions, tsBuffer.String())
				tsBuffer.Reset()
			}
			continue
		}

		if reGoJSX.MatchString(line) {
			line = reGoJSX.ReplaceAllString(line, `Render("$1", $2)`)
		}

		goBuffer.WriteString(line + "\n")
	}

	pf.GoCode = goBuffer.String()
	return pf
}

// GENERATION
func GenerateAndRun(pf *ParsedFile) {
	startTotal := time.Now()
	buildDir := "./.tsgo_build"
	os.RemoveAll(buildDir)
	os.MkdirAll(buildDir, 0755)

	// --- APP.TSX ---
	startTask("Generating Frontend Logic...")
	var tsx strings.Builder
	tsx.WriteString("import React from 'react';\n")
	tsx.WriteString("import { createRoot } from 'react-dom/client';\n")
	
	for _, imp := range pf.TSImports { 
		if !strings.Contains(imp, "import React from 'react'") {
			tsx.WriteString(imp + "\n") 
		}
	}
	
	tsx.WriteString("\n// TYPES\n")
	for _, iface := range pf.TSInterfaces { tsx.WriteString(iface + "\n") }
	tsx.WriteString("\n// COMPONENTS\n")
	for _, fn := range pf.TSFunctions { tsx.WriteString(fn + "\n") }
	
	tsx.WriteString("\nconst registry: any = {\n")
	for _, comp := range pf.ClientComponents {
		tsx.WriteString(fmt.Sprintf("  '%s': %s,\n", comp, comp))
	}
	tsx.WriteString("};\n")
	
	tsx.WriteString(`
	const ErrorOverlay = ({ error }: { error: any }) => (
		<div style={{position:'fixed', top:0, left:0, width:'100%', height:'100%', background:'#000', color:'#ff5555', padding:'20px', zIndex:9999, whiteSpace:'pre-wrap', fontFamily:'monospace', overflow:'auto'}}>
			<h2 style={{borderBottom:'1px solid #333', paddingBottom:'10px', color:'white'}}>CRITICAL ERROR</h2>
			<div style={{fontSize:'14px', lineHeight:'1.5'}}>{error.toString()}</div>
			<div style={{marginTop:'20px', fontSize:'12px', color:'#888'}}>Check console for details.</div>
		</div>
	);
	const SafeHydrate = ({ component: Component, props }: any) => {
		try { return <Component {...props} />; } catch (e) { return <ErrorOverlay error={e} />; }
	};
	const hydrate = () => {
		window.onerror = function(msg, url, lineNo, columnNo, error) {
			const root = document.createElement('div');
			document.body.appendChild(root);
			createRoot(root).render(<ErrorOverlay error={msg} />);
			return false;
		};
		document.querySelectorAll('[data-r-island]').forEach(el => {
			const name = el.getAttribute('data-r-island');
			const b64 = el.getAttribute('data-props');
			if (name && registry[name]) {
				try {
					const jsonStr = atob(b64 || ''); 
					const props = jsonStr ? JSON.parse(jsonStr) : {};
					createRoot(el).render(<SafeHydrate component={registry[name]} props={props} />);
				} catch(e) { console.error('Hydration failed:', e); }
			} else {
				console.error("Component NOT FOUND:", name);
			}
		});
	};
	if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', hydrate);
	else hydrate();
	`)
	os.WriteFile(buildDir+"/app.tsx", []byte(tsx.String()), 0644)
	stopTask()

	//  MAIN.GO
	startTask("Constructing Go Backend...")
	var goB strings.Builder
	goB.WriteString("package main\n\nimport (\n")
	
	// FIX: Added "net" and "bufio" for Hijacker support
	imports := map[string]bool{
		"\"net/http\"": true, "\"encoding/json\"": true, "\"fmt\"": true, "\"encoding/base64\"": true, 
		"\"time\"": true, "\"github.com/fatih/color\"": true, 
		"\"net\"": true, "\"bufio\"": true,
	}
	for _, u := range pf.UserImports { imports[u] = true }
	for k := range imports { goB.WriteString("\t" + k + "\n") }
	goB.WriteString(")\n\n")
	
	goB.WriteString(pf.GoCode)

	goB.WriteString("\nfunc main() {\n")
	goB.WriteString("\thttp.HandleFunc(\"/bundle.js\", logRequest(func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, \"./.tsgo_build/bundle.js\") }))\n")
	for _, act := range pf.ServerActions {
		goB.WriteString(fmt.Sprintf("\thttp.HandleFunc(\"/api/%s\", logRequest(%s))\n", act, act))
	}

	if pf.EntryPoint == "" { logError("No entry point found!") }

	goB.WriteString(fmt.Sprintf(`
	http.HandleFunc("/", logRequest(func(w http.ResponseWriter, r *http.Request) {
		p := %s()
		if p.Background == "" { p.Background = "bg-[#09090b]" }
		if p.Title == "" { p.Title = "Tsgo App" }
		w.Header().Set("Content-Security-Policy", "default-src * 'unsafe-inline' 'unsafe-eval' data: blob:;")
		html := fmt.Sprintf(`+"`"+`<!DOCTYPE html>
<html lang="en" class="antialiased">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%%s</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<style>body { color: #E0E0E0; margin: 0; } ::-webkit-scrollbar { width: 6px; } ::-webkit-scrollbar-thumb { background: #333; border-radius: 3px; }</style>
</head>
<body class="%%s min-h-screen">
	%%s
	<script src="/bundle.js"></script>
</body>
</html>`+"`"+`, p.Title, p.Background, p.Body)
		w.Write([]byte(html))
	}))
	fmt.Println("")
	color.Cyan("[TSGO] Server running at: http://localhost:8080")
	color.HiBlack("[TSGO] Press Ctrl+C to quit")
	fmt.Println("")
	http.ListenAndServe(":8080", nil)
}`, pf.EntryPoint))

	// FIX: Added Hijack() implementation to statusWriter
	goB.WriteString(`
type Page struct { Title, Description, Body, Background string }
func logRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next(ww, r)
		duration := time.Since(start)
		methodColor := color.New(color.FgHiCyan).SprintFunc()
		statusColor := color.New(color.FgGreen).SprintFunc()
		if ww.status >= 400 { statusColor = color.New(color.FgYellow).SprintFunc() }
		if ww.status >= 500 { statusColor = color.New(color.FgRed).SprintFunc() }
		fmt.Printf("%s %s %s %s\n", methodColor(fmt.Sprintf("[%s]", r.Method)), r.URL.Path, statusColor(fmt.Sprintf("%d", ww.status)), color.HiBlackString("(%v)", duration))
	}
}
type statusWriter struct { http.ResponseWriter; status int }
func (w *statusWriter) WriteHeader(status int) { w.status = status; w.ResponseWriter.WriteHeader(status) }

// WEBSOCKET FIX: Implement http.Hijacker
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := w.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, fmt.Errorf("hijack not supported")
}

func RenderComponent(n string, d interface{}) string {
	b, _ := json.Marshal(map[string]interface{}{"data": d})
	b64 := base64.StdEncoding.EncodeToString(b)
	return fmt.Sprintf("<div data-r-island='%s' data-props='%s'></div>", n, b64)
}
func Render(n string, d interface{}) string { return RenderComponent(n, d) }
type component = string
`)
	os.WriteFile(buildDir+"/main.go", []byte(goB.String()), 0644)
	stopTask()

	startTask("Bundling & Minifying Assets...")
	cmdName := "npx"
	if runtime.GOOS == "windows" { cmdName = "npx.cmd" }
	cmd := exec.Command(cmdName, "esbuild", buildDir+"/app.tsx", "--bundle", "--outfile="+buildDir+"/bundle.js", "--platform=browser", "--loader:.tsx=tsx", "--minify", "--sourcemap=inline")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil { logError(fmt.Sprintf("Esbuild Failed:\n%s", stderr.String())) }
	stopTask()

	logSuccess(fmt.Sprintf("Build completed in %v", time.Since(startTotal)))
	runCmd := exec.Command("go", "run", buildDir+"/main.go")
	runCmd.Stdout = os.Stdout
	runCmd.Stderr = os.Stderr
	runCmd.Run()
}

func main() {
	initUI()
	if len(os.Args) < 3 { logError("Usage: go run main.go run <file.tsgo>") }
	logInfo("PARSER", fmt.Sprintf("Processing %s...", os.Args[2]))
	GenerateAndRun(ParseTsgo(os.Args[2]))
}