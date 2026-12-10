package com.speaktype.app;

import org.json.JSONObject;
import java.util.Locale;
import java.util.regex.Pattern;

public final class CodeEngine {

    private CodeEngine() {}

    public static JSONObject process(String transcript, String speechLang, String mode, String codeLang) {
        JSONObject wrapper = new JSONObject();
        JSONObject result = new JSONObject();
        try {
            String raw = transcript == null ? "" : transcript.trim();
            if (raw.isEmpty()) {
                result.put("kind", "text");
                result.put("output", "");
                result.put("source", "android-engine");
                wrapper.put("result", result);
                return wrapper;
            }

            String normalized = normalizeHinglish(raw);
            String m = (mode == null || mode.trim().isEmpty()) ? "dictate" : mode.trim().toLowerCase(Locale.US);

            if ("dictate".equals(m)) {
                result.put("kind", "text");
                result.put("output", formatDictation(normalized));
                result.put("source", "android-dictation");
                wrapper.put("result", result);
                return wrapper;
            }

            if ("assistant".equals(m)) {
                String low = normalized.toLowerCase(Locale.US);
                result.put("kind", "assistant");
                result.put("source", "android-assistant");
                if (low.startsWith("google ") || low.startsWith("search google for ")) {
                    String q = low.replaceFirst("^(search google for |google )", "").trim();
                    result.put("action", "google_search");
                    result.put("query", q);
                    result.put("output", "Searching Google for: " + q);
                } else {
                    result.put("action", "google_search");
                    result.put("query", normalized);
                    result.put("output", "Assistant: " + normalized);
                }
                wrapper.put("result", result);
                return wrapper;
            }

            String lang = resolveCodeLang(codeLang, normalized);
            String code = generateCode(normalized, lang);
            result.put("kind", "code");
            result.put("output", code);
            result.put("detectedCodeLang", lang);
            result.put("source", "android-offline-engine");
            wrapper.put("result", result);
        } catch (Exception e) {
            try {
                result.put("kind", "text");
                result.put("output", transcript);
                wrapper.put("result", result);
                wrapper.put("error", e.getMessage());
            } catch (Exception ignored) {}
        }
        return wrapper;
    }

    public static String normalizeHinglish(String input) {
        String s = input.trim();
        String[][] rules = {
            {"html five", "html5"},
            {"java script", "javascript"},
            {"type script", "typescript"},
            {"pie thon", "python"},
            {"nav bar", "navbar"},
            {"login page", "login form"},
            {"banao", "create"},
            {"bana do", "create"},
            {"likho", "write"},
            {"ek ", "a "},
            {"aur ", "and "}
        };
        for (String[] pair : rules) {
            s = s.replaceAll("(?i)\\b" + Pattern.quote(pair[0]) + "\\b", pair[1]);
        }
        return s.replaceAll("\\s+", " ").trim();
    }

    public static String formatDictation(String text) {
        String s = text;
        s = s.replaceAll("(?i)\\bnew paragraph\\b", "\n\n");
        s = s.replaceAll("(?i)\\bnew line\\b", "\n");
        s = s.replaceAll("(?i)\\bfull stop\\b", ".");
        s = s.replaceAll("(?i)\\bperiod\\b", ".");
        s = s.replaceAll("(?i)\\bcomma\\b", ",");
        s = s.replaceAll("(?i)\\bquestion mark\\b", "?");
        s = s.replaceAll("(?i)\\bexclamation mark\\b", "!");
        s = s.replaceAll("\\s+([.,?!:;)])", "$1");
        if (!s.isEmpty()) {
            s = Character.toUpperCase(s.charAt(0)) + s.substring(1);
        }
        return s.trim();
    }

    public static String resolveCodeLang(String selected, String prompt) {
        if (selected != null && !selected.trim().isEmpty() && !"auto".equalsIgnoreCase(selected.trim())) {
            return selected.trim().toLowerCase(Locale.US);
        }
        String low = prompt.toLowerCase(Locale.US);
        if (containsAny(low, "todo app", "portfolio", "landing page", "website")) return "webapp";
        if (containsAny(low, "html", "login form", "navbar", "form", "table") && !low.contains("sql")) return "html";
        if (containsAny(low, "css", "flexbox", "grid", "style", "spinner")) return "css";
        if (containsAny(low, "sql", "create table", "select ", "insert ")) return "sql";
        if (containsAny(low, "python", "def ", "flask", "csv")) return "python";
        if (containsAny(low, "golang", "go ", "struct")) return "go";
        if (containsAny(low, "rust", "cargo")) return "rust";
        if (containsAny(low, "java", "system.out")) return "java";
        if (containsAny(low, "c++", "cpp", "cout")) return "cpp";
        return "javascript";
    }

    private static String generateCode(String prompt, String lang) {
        String low = prompt.toLowerCase(Locale.US);

        if ("html".equals(lang) || "webapp".equals(lang)) {
            if (containsAny(low, "login", "sign in")) {
                return "<form class=\"login-form\" action=\"/login\" method=\"POST\">\n"
                     + "  <h2>Sign In</h2>\n"
                     + "  <label for=\"email\">Email</label>\n"
                     + "  <input id=\"email\" type=\"email\" required />\n"
                     + "  <label for=\"password\">Password</label>\n"
                     + "  <input id=\"password\" type=\"password\" minlength=\"6\" required />\n"
                     + "  <button type=\"submit\">Sign In</button>\n"
                     + "</form>\n";
            }
            if (containsAny(low, "navbar", "navigation")) {
                return "<header class=\"site-header\">\n"
                     + "  <nav class=\"navbar\">\n"
                     + "    <a href=\"/\" class=\"brand\">SpeakType</a>\n"
                     + "    <ul><li><a href=\"#home\">Home</a></li><li><a href=\"#contact\">Contact</a></li></ul>\n"
                     + "  </nav>\n"
                     + "</header>\n";
            }
            return "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n  <meta charset=\"UTF-8\" />\n"
                 + "  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" />\n"
                 + "  <title>SpeakType Page</title>\n</head>\n<body>\n  <main><h1>" + prompt + "</h1></main>\n</body>\n</html>\n";
        }

        if ("css".equals(lang)) {
            if (containsAny(low, "flex", "center")) {
                return ".center-container {\n  display: flex;\n  justify-content: center;\n  align-items: center;\n  min-height: 100vh;\n}\n";
            }
            return ".card {\n  padding: 1.5rem;\n  border-radius: 12px;\n  background: #141418;\n  color: #f4f4f5;\n}\n";
        }

        if ("sql".equals(lang)) {
            return "CREATE TABLE IF NOT EXISTS users (\n"
                 + "    id INTEGER PRIMARY KEY AUTOINCREMENT,\n"
                 + "    name VARCHAR(255) NOT NULL,\n"
                 + "    email VARCHAR(255) UNIQUE NOT NULL,\n"
                 + "    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP\n"
                 + ");\n";
        }

        if (containsAny(low, "validate email", "email validation")) {
            if ("python".equals(lang)) {
                return "import re\n\ndef is_valid_email(email: str) -> bool:\n    return bool(re.match(r'^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$', email.strip()))\n";
            }
            return "export function isValidEmail(email) {\n  return /^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$/.test(String(email).trim());\n}\n";
        }

        if (containsAny(low, "factorial")) {
            if ("python".equals(lang)) {
                return "def factorial(n: int) -> int:\n    result = 1\n    for i in range(2, n + 1):\n        result *= i\n    return result\n";
            }
            return "export function factorial(n) {\n  let result = 1;\n  for (let i = 2; i <= n; i++) result *= i;\n  return result;\n}\n";
        }

        String fnName = toCamelCase(prompt);
        if ("python".equals(lang)) {
            return "def " + toSnakeCase(prompt) + "(data=None):\n    return {\"status\": \"ok\", \"data\": data}\n";
        }
        if ("go".equals(lang)) {
            return "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"" + prompt + "\")\n}\n";
        }
        return "export function " + fnName + "(data = null) {\n  return { status: 'ok', data };\n}\n";
    }

    private static boolean containsAny(String haystack, String... needles) {
        for (String n : needles) {
            if (haystack.contains(n)) return true;
        }
        return false;
    }

    private static String toSnakeCase(String s) {
        String clean = s.replaceAll("[^a-zA-Z0-9\\s]+", "").trim().toLowerCase(Locale.US);
        if (clean.isEmpty()) return "run_task";
        return clean.replaceAll("\\s+", "_");
    }

    private static String toCamelCase(String s) {
        String[] parts = s.replaceAll("[^a-zA-Z0-9\\s]+", "").trim().toLowerCase(Locale.US).split("\\s+");
        if (parts.length == 0 || parts[0].isEmpty()) return "runTask";
        StringBuilder sb = new StringBuilder(parts[0]);
        for (int i = 1; i < parts.length; i++) {
            if (!parts[i].isEmpty()) {
                sb.append(Character.toUpperCase(parts[i].charAt(0))).append(parts[i].substring(1));
            }
        }
        return sb.toString();
    }
}
