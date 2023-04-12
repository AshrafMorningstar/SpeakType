package codeengine

import (
	"fmt"
	"regexp"
	"strings"
)

func resolveCodeLang(selected, prompt string) string {
	sel := strings.ToLower(strings.TrimSpace(selected))
	if sel != "" && sel != "auto" {
		return sel
	}

	low := strings.ToLower(prompt)

	if hasAny(low, "todo app", "to do app", "calculator app", "landing page", "portfolio", "full website", "web app", "dark mode website", "website with", "pricing page") {
		return "webapp"
	}
	if hasAny(low, "html", "webpage", "web page", "boilerplate", "navbar", "nav bar", "login form", "signup form", "contact form", "hero section", "card", "modal", "table", "button", "div", "footer", "header", "form", "input", "gallery", "sidebar") &&
		!hasAny(low, "sql", "create table", "python", "css", "style", "flexbox", "grid") {
		return "html"
	}
	if hasAny(low, "css", "style", "flexbox", "grid layout", "glassmorphism", "dark theme", "animation", "keyframes", "hover", "center div", "media query", "gradient", "spinner") {
		return "css"
	}
	if hasAny(low, "sql", "select ", "create table", "insert into", "update ", "delete from", "inner join", "database query", "users table") {
		return "sql"
	}
	if hasAny(low, "python", "def ", "flask", "fastapi", "pandas", "numpy", "list comprehension", "pip ", "django", "dictionary", "csv") {
		return "python"
	}
	if hasAny(low, "golang", "go ", "goroutine", "channel", "fmt.", "gin ", "struct ") {
		return "go"
	}
	if hasAny(low, "rust", "cargo", "fn main", "match ", "impl ", "vec!") {
		return "rust"
	}
	if hasAny(low, "typescript", "interface ", "type alias", "enum ", "tsx", "angular") {
		return "typescript"
	}
	if hasAny(low, "java", "system.out", "public static", "arraylist", "spring") {
		return "java"
	}
	if hasAny(low, "c++", "cpp", "cout", "cin", "iostream", "std::", "vector") {
		return "cpp"
	}
	if hasAny(low, "bash", "shell", "powershell", "terminal script", "chmod", "grep", "git commit", "backup folder", "kill port") {
		return "shell"
	}
	return "javascript"
}

func generateOfflineCode(prompt, lang string) string {
	low := strings.ToLower(strings.TrimSpace(prompt))

	if lang == "webapp" || lang == "html" {
		if code, ok := matchWebCode(low, prompt, lang); ok {
			return code
		}
	}
	if lang == "css" {
		if code, ok := matchCSSCode(low, prompt); ok {
			return code
		}
	}
	if lang == "sql" {
		if code, ok := matchSQLCode(low, prompt); ok {
			return code
		}
	}
	if lang == "shell" {
		if code, ok := matchShellCode(low, prompt); ok {
			return code
		}
	}

	if code, ok := matchGeneralLangCode(low, prompt, lang); ok {
		return code
	}

	if code, ok := matchSpokenStatement(low, prompt, lang); ok {
		return code
	}

	return buildObjectiveScaffold(prompt, lang)
}

func hasAny(haystack string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(haystack, n) {
			return true
		}
	}
	return false
}

func countHits(haystack string, needles ...string) int {
	n := 0
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			n++
		}
	}
	return n
}

func toSnakeCase(s string) string {
	s = regexp.MustCompile(`[^a-zA-Z0-9\s]+`).ReplaceAllString(strings.TrimSpace(s), "")
	words := strings.Fields(strings.ToLower(s))
	if len(words) == 0 {
		return "run_task"
	}
	return strings.Join(words, "_")
}

func toCamelCase(s string) string {
	s = regexp.MustCompile(`[^a-zA-Z0-9\s]+`).ReplaceAllString(strings.TrimSpace(s), "")
	words := strings.Fields(strings.ToLower(s))
	if len(words) == 0 {
		return "runTask"
	}
	for i := 1; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
	}
	return strings.Join(words, "")
}

func toPascalCase(s string) string {
	s = regexp.MustCompile(`[^a-zA-Z0-9\s]+`).ReplaceAllString(strings.TrimSpace(s), "")
	words := strings.Fields(strings.ToLower(s))
	if len(words) == 0 {
		return "RunTask"
	}
	for i := range words {
		words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
	}
	return strings.Join(words, "")
}

func extractIdentifier(low, marker, fallback string) string {
	idx := strings.Index(low, marker)
	if idx == -1 {
		return fallback
	}
	rest := strings.TrimSpace(low[idx+len(marker):])
	for _, stop := range []string{" with ", " that ", " which ", " taking ", " returning ", " from ", " on "} {
		if sIdx := strings.Index(rest, stop); sIdx != -1 {
			rest = rest[:sIdx]
		}
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return fallback
	}
	return rest
}

func extractParams(low string) []string {
	for _, marker := range []string{"with parameters ", "with parameter ", "with params ", "with arguments ", "taking "} {
		if idx := strings.Index(low, marker); idx != -1 {
			rest := strings.TrimSpace(low[idx+len(marker):])
			rest = strings.ReplaceAll(rest, " and ", ",")
			parts := strings.Split(rest, ",")
			var out []string
			for _, p := range parts {
				clean := toCamelCase(p)
				if clean != "" && clean != "runTask" {
					out = append(out, clean)
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return []string{"data"}
}

// buildObjectiveScaffold synthesizes clean starter logic tailored to action verbs in the spoken objective.
func buildObjectiveScaffold(prompt, lang string) string {
	low := strings.ToLower(prompt)
	fnSnake := toSnakeCase(prompt)
	fnCamel := toCamelCase(prompt)
	fnPascal := toPascalCase(prompt)

	// Infer smart body snippet based on verb intent.
	isAdd := hasAny(low, "add ", "sum ", "total ")
	isValidate := hasAny(low, "validate", "verify", "check ")
	isConvert := hasAny(low, "convert", "transform", "format")

	switch lang {
	case "python":
		if isAdd {
			return fmt.Sprintf("def %s(a: float, b: float) -> float:\n    return a + b\n\nif __name__ == \"__main__\":\n    print(%s(10, 20))\n", fnSnake, fnSnake)
		}
		if isValidate {
			return fmt.Sprintf("def %s(value: str) -> bool:\n    cleaned = value.strip()\n    return len(cleaned) > 0\n\nif __name__ == \"__main__\":\n    print(%s(\"sample\"))\n", fnSnake, fnSnake)
		}
		if isConvert {
			return fmt.Sprintf("def %s(value: str) -> str:\n    return value.strip().upper()\n\nif __name__ == \"__main__\":\n    print(%s(\"sample\"))\n", fnSnake, fnSnake)
		}
		return fmt.Sprintf("def %s(data=None):\n    \"\"\"Objective: %s\"\"\"\n    items = data if data is not None else []\n    return {\"status\": \"ok\", \"count\": len(items), \"items\": items}\n\nif __name__ == \"__main__\":\n    print(%s([1, 2, 3]))\n", fnSnake, prompt, fnSnake)

	case "javascript":
		if isAdd {
			return fmt.Sprintf("export function %s(a, b) {\n  return Number(a) + Number(b);\n}\n\nconsole.log(%s(10, 20));\n", fnCamel, fnCamel)
		}
		if isValidate {
			return fmt.Sprintf("export function %s(value) {\n  return typeof value === 'string' && value.trim().length > 0;\n}\n", fnCamel)
		}
		return fmt.Sprintf("export function %s(items = []) {\n  return {\n    status: 'ok',\n    count: items.length,\n    items,\n  };\n}\n\nconsole.log(%s([1, 2, 3]));\n", fnCamel, fnCamel)

	case "typescript":
		return fmt.Sprintf("export interface TaskResult<T> {\n  status: 'ok' | 'error';\n  data: T;\n}\n\nexport function %s<T>(data: T): TaskResult<T> {\n  return { status: 'ok', data };\n}\n", fnCamel)

	case "go":
		return fmt.Sprintf("package main\n\nimport \"fmt\"\n\nfunc %s(items []string) int {\n\tfor _, item := range items {\n\t\tfmt.Println(item)\n\t}\n\treturn len(items)\n}\n\nfunc main() {\n\t%s([]string{\"ready\"})\n}\n", fnPascal, fnPascal)

	case "rust":
		return fmt.Sprintf("fn %s(items: &[&str]) -> usize {\n    for item in items {\n        println!(\"{}\", item);\n    }\n    items.len()\n}\n\nfn main() {\n    let count = %s(&[\"ready\"]);\n    println!(\"Processed {} items\", count);\n}\n", fnSnake, fnSnake)

	case "java":
		return fmt.Sprintf("public class Main {\n    public static String %s(String input) {\n        return input == null ? \"\" : input.trim();\n    }\n\n    public static void main(String[] args) {\n        System.out.println(%s(\"%s\"));\n    }\n}\n", fnCamel, fnCamel, prompt)

	case "cpp":
		return fmt.Sprintf("#include <iostream>\n#include <string>\n\nstd::string %s(const std::string& input) {\n    return input;\n}\n\nint main() {\n    std::cout << %s(\"%s\") << std::endl;\n    return 0;\n}\n", fnCamel, fnCamel, prompt)

	case "html":
		return fmt.Sprintf(`<section class="card">
  <h2>%s</h2>
  <p>Structured content section ready for customization.</p>
  <button type="button">Action</button>
</section>
`, prompt)

	case "css":
		return fmt.Sprintf(`.component {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  padding: 1.5rem;
  border-radius: 12px;
  background: #ffffff;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
}
`)

	default:
		return fmt.Sprintf("// %s\n", prompt)
	}
}
