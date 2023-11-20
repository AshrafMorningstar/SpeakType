package codeengine

import (
	"fmt"
	"regexp"
	"strings"
)

func matchGeneralLangCode(low, raw, lang string) (string, bool) {
	switch {
	case hasAny(low, "hello world"):
		return tplHelloWorld(lang), true
	case hasAny(low, "validate email", "email validation", "check email"):
		return tplValidateEmail(lang), true
	case hasAny(low, "password generator", "random password", "generate password"):
		return tplPasswordGen(lang), true
	case hasAny(low, "calculator"):
		return tplCalculatorLang(lang), true
	case hasAny(low, "even or odd", "odd or even"):
		return tplEvenOdd(lang), true
	case hasAny(low, "reverse string", "reverse text"):
		return tplReverseString(lang), true
	case hasAny(low, "countdown", "timer"):
		return tplCountdown(lang), true
	case hasAny(low, "csv"):
		return tplCSVRead(lang), true
	case hasAny(low, "factorial"):
		return tplFactorial(lang), true
	case hasAny(low, "fibonacci"):
		return tplFibonacci(lang), true
	case hasAny(low, "palindrome"):
		return tplPalindrome(lang), true
	case hasAny(low, "prime"):
		return tplPrime(lang), true
	case hasAny(low, "binary search"):
		return tplBinarySearch(lang), true
	case hasAny(low, "sort"):
		return tplSort(lang), true
	case hasAny(low, "rest api", "web server", "http server", "express", "flask", "fastapi"):
		return tplWebServer(lang), true
	case hasAny(low, "fetch", "http request", "api call"):
		return tplFetchAPI(lang), true
	case hasAny(low, "read file"):
		return tplReadFile(lang), true
	case hasAny(low, "write file"):
		return tplWriteFile(lang), true
	case hasAny(low, "react component", "counter component"):
		name := toPascalCase(extractIdentifier(low, "component ", "Counter"))
		return fmt.Sprintf(`import { useState } from 'react';

export default function %s() {
  const [count, setCount] = useState(0);

  return (
    <section className="card">
      <h2>%s: {count}</h2>
      <button type="button" onClick={() => setCount((c) => c + 1)}>
        Increment
      </button>
    </section>
  );
}
`, name, name), true
	case hasAny(low, "for loop", "loop from"):
		return tplForLoop(low, lang), true
	case hasAny(low, "while loop"):
		return tplWhileLoop(lang), true
	case hasAny(low, "if else", "if condition"):
		return tplIfElse(lang), true
	case hasAny(low, "try catch", "error handling", "try except"):
		return tplTryCatch(lang), true
	case hasAny(low, "class ", "create class", "struct "):
		return tplClass(low, lang), true
	case hasAny(low, "function ", "def ", "method ", "create a function", "write a function"):
		return tplFunction(low, lang), true
	}
	return "", false
}

func matchSpokenStatement(low, raw, lang string) (string, bool) {
	if strings.HasPrefix(low, "print ") || strings.HasPrefix(low, "console log ") || strings.HasPrefix(low, "log ") {
		msg := strings.TrimSpace(regexp.MustCompile(`^(?i)(print|console log|log)\s+`).ReplaceAllString(raw, ""))
		switch lang {
		case "python":
			return fmt.Sprintf("print(%q)\n", msg), true
		case "go":
			return fmt.Sprintf("fmt.Println(%q)\n", msg), true
		case "rust":
			return fmt.Sprintf("println!(\"%s\");\n", msg), true
		case "java":
			return fmt.Sprintf("System.out.println(%q);\n", msg), true
		case "cpp":
			return fmt.Sprintf("std::cout << %q << std::endl;\n", msg), true
		default:
			return fmt.Sprintf("console.log(%q);\n", msg), true
		}
	}

	if strings.HasPrefix(low, "comment ") {
		note := strings.TrimSpace(raw[len("comment "):])
		if lang == "python" || lang == "shell" {
			return "# " + note + "\n", true
		}
		if lang == "sql" {
			return "-- " + note + "\n", true
		}
		if lang == "html" {
			return "<!-- " + note + " -->\n", true
		}
		return "// " + note + "\n", true
	}

	if strings.HasPrefix(low, "import ") {
		mod := strings.TrimSpace(raw[len("import "):])
		switch lang {
		case "python":
			return "import " + toSnakeCase(mod) + "\n", true
		case "go":
			return fmt.Sprintf("import %q\n", mod), true
		case "rust":
			return "use " + toSnakeCase(mod) + ";\n", true
		case "cpp":
			return fmt.Sprintf("#include <%s>\n", mod), true
		default:
			return fmt.Sprintf("import %s from '%s';\n", toCamelCase(mod), mod), true
		}
	}

	if m := regexp.MustCompile(`(?i)^(?:variable|var|let|const)\s+([a-z0-9_\s]+?)\s+(?:equals|equal|=|is)\s+(.+)$`).FindStringSubmatch(raw); len(m) == 3 {
		nameSnake := toSnakeCase(m[1])
		nameCamel := toCamelCase(m[1])
		val := strings.TrimSpace(m[2])
		if !regexp.MustCompile(`^(-?\d+(\.\d+)?|true|false|null|none|\[.*\]|\{.*\})$`).MatchString(strings.ToLower(val)) {
			val = fmt.Sprintf("%q", val)
		}
		switch lang {
		case "python":
			return fmt.Sprintf("%s = %s\n", nameSnake, val), true
		case "go":
			return fmt.Sprintf("%s := %s\n", nameCamel, val), true
		case "rust":
			return fmt.Sprintf("let %s = %s;\n", nameSnake, val), true
		default:
			return fmt.Sprintf("const %s = %s;\n", nameCamel, val), true
		}
	}

	return "", false
}

func tplValidateEmail(lang string) string {
	switch lang {
	case "python":
		return "import re\n\ndef is_valid_email(email: str) -> bool:\n    pattern = r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$'\n    return bool(re.match(pattern, email.strip()))\n"
	case "go":
		return "import \"net/mail\"\n\nfunc IsValidEmail(email string) bool {\n\t_, err := mail.ParseAddress(email)\n\treturn err == nil\n}\n"
	default:
		return "export function isValidEmail(email) {\n  return /^[^\\s@]+@[^\\s@]+\\.[^\\s@]+$/.test(String(email).trim());\n}\n"
	}
}

func tplPasswordGen(lang string) string {
	switch lang {
	case "python":
		return "import secrets\nimport string\n\ndef generate_password(length: int = 16) -> str:\n    chars = string.ascii_letters + string.digits + \"!@#$%^&*\"\n    return \"\".join(secrets.choice(chars) for _ in range(length))\n\nif __name__ == \"__main__\":\n    print(generate_password())\n"
	default:
		return "export function generatePassword(length = 16) {\n  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*';\n  let out = '';\n  for (let i = 0; i < length; i++) {\n    out += chars[Math.floor(Math.random() * chars.length)];\n  }\n  return out;\n}\n"
	}
}

func tplCalculatorLang(lang string) string {
	switch lang {
	case "python":
		return `def calculate(a: float, op: str, b: float) -> float:
    if op == "+": return a + b
    if op == "-": return a - b
    if op == "*": return a * b
    if op == "/":
        if b == 0:
            raise ValueError("Cannot divide by zero")
        return a / b
    raise ValueError(f"Unsupported operator: {op}")

if __name__ == "__main__":
    a = float(input("First number: "))
    op = input("Operator (+ - * /): ").strip()
    b = float(input("Second number: "))
    print("Result:", calculate(a, op, b))
`
	case "go":
		return `package main

import (
	"fmt"
	"os"
)

func calculate(a float64, op string, b float64) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("cannot divide by zero")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operator %s", op)
	}
}

func main() {
	res, err := calculate(12, "+", 8)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Result:", res)
}
`
	default:
		return `export function calculate(a, op, b) {
  switch (op) {
    case '+': return a + b;
    case '-': return a - b;
    case '*': return a * b;
    case '/':
      if (b === 0) throw new Error('Cannot divide by zero');
      return a / b;
    default:
      throw new Error('Unsupported operator');
  }
}
`
	}
}

func tplEvenOdd(lang string) string {
	if lang == "python" {
		return "def is_even(n: int) -> bool:\n    return n % 2 == 0\n"
	}
	return "export function isEven(n) {\n  return n % 2 === 0;\n}\n"
}

func tplReverseString(lang string) string {
	if lang == "python" {
		return "def reverse_string(text: str) -> str:\n    return text[::-1]\n"
	}
	return "export function reverseString(text) {\n  return [...text].reverse().join('');\n}\n"
}

func tplCountdown(lang string) string {
	if lang == "python" {
		return "import time\n\ndef countdown(seconds: int):\n    for s in range(seconds, 0, -1):\n        print(s)\n        time.sleep(1)\n    print(\"Done!\")\n"
	}
	return "export function countdown(seconds, onTick) {\n  let remaining = seconds;\n  const id = setInterval(() => {\n    onTick(remaining);\n    if (remaining-- <= 0) clearInterval(id);\n  }, 1000);\n}\n"
}

func tplCSVRead(lang string) string {
	if lang == "python" {
		return "import csv\n\nwith open(\"data.csv\", newline=\"\", encoding=\"utf-8\") as f:\n    reader = csv.DictReader(f)\n    rows = list(reader)\n    print(f\"Loaded {len(rows)} rows\")\n"
	}
	return "import { readFile } from 'node:fs/promises';\n\nconst raw = await readFile('data.csv', 'utf8');\nconst rows = raw.trim().split('\\n').map((line) => line.split(','));\nconsole.log(rows);\n"
}

func tplHelloWorld(lang string) string {
	switch lang {
	case "python":
		return "def main():\n    print(\"Hello, World!\")\n\nif __name__ == \"__main__\":\n    main()\n"
	case "go":
		return "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello, World!\")\n}\n"
	case "rust":
		return "fn main() {\n    println!(\"Hello, World!\");\n}\n"
	case "java":
		return "public class Main {\n    public static void main(String[] args) {\n        System.out.println(\"Hello, World!\");\n    }\n}\n"
	case "cpp":
		return "#include <iostream>\n\nint main() {\n    std::cout << \"Hello, World!\" << std::endl;\n    return 0;\n}\n"
	case "typescript":
		return "function main(): void {\n  console.log('Hello, World!');\n}\n\nmain();\n"
	default:
		return "function main() {\n  console.log('Hello, World!');\n}\n\nmain();\n"
	}
}

func tplFunction(low, lang string) string {
	nameRaw := extractIdentifier(low, "function ", "")
	if nameRaw == "" {
		nameRaw = extractIdentifier(low, "def ", "")
	}
	if nameRaw == "" {
		nameRaw = extractIdentifier(low, "method ", "processData")
	}
	params := extractParams(low)
	snake := toSnakeCase(nameRaw)
	camel := toCamelCase(nameRaw)
	pascal := toPascalCase(nameRaw)
	isAsync := strings.Contains(low, "async")

	switch lang {
	case "python":
		prefix := "def"
		if isAsync {
			prefix = "async def"
		}
		return fmt.Sprintf("%s %s(%s):\n    \"\"\"Implements %s.\"\"\"\n    return (%s)\n", prefix, snake, strings.Join(params, ", "), snake, strings.Join(params, ", "))
	case "typescript":
		typed := make([]string, len(params))
		for i, p := range params {
			typed[i] = p + ": unknown"
		}
		if isAsync {
			return fmt.Sprintf("export async function %s(%s): Promise<unknown> {\n  return { %s };\n}\n", camel, strings.Join(typed, ", "), strings.Join(params, ", "))
		}
		return fmt.Sprintf("export function %s(%s): unknown {\n  return { %s };\n}\n", camel, strings.Join(typed, ", "), strings.Join(params, ", "))
	case "go":
		typed := make([]string, len(params))
		for i, p := range params {
			typed[i] = p + " any"
		}
		return fmt.Sprintf("func %s(%s) (any, error) {\n\treturn %s, nil\n}\n", pascal, strings.Join(typed, ", "), params[0])
	case "rust":
		typed := make([]string, len(params))
		for i, p := range params {
			typed[i] = toSnakeCase(p) + ": i64"
		}
		return fmt.Sprintf("fn %s(%s) -> i64 {\n    %s\n}\n", snake, strings.Join(typed, ", "), toSnakeCase(params[0]))
	case "java":
		typed := make([]string, len(params))
		for i, p := range params {
			typed[i] = "Object " + p
		}
		return fmt.Sprintf("public static Object %s(%s) {\n    return %s;\n}\n", camel, strings.Join(typed, ", "), params[0])
	case "cpp":
		typed := make([]string, len(params))
		for i, p := range params {
			typed[i] = "auto " + p
		}
		return fmt.Sprintf("auto %s(%s) {\n    return %s;\n}\n", camel, strings.Join(typed, ", "), params[0])
	default:
		if isAsync {
			return fmt.Sprintf("export async function %s(%s) {\n  return { %s };\n}\n", camel, strings.Join(params, ", "), strings.Join(params, ", "))
		}
		return fmt.Sprintf("export function %s(%s) {\n  return { %s };\n}\n", camel, strings.Join(params, ", "), strings.Join(params, ", "))
	}
}

func tplClass(low, lang string) string {
	nameRaw := extractIdentifier(low, "class ", "")
	if nameRaw == "" {
		nameRaw = extractIdentifier(low, "struct ", "Item")
	}
	pascal := toPascalCase(nameRaw)
	switch lang {
	case "python":
		return fmt.Sprintf("class %s:\n    def __init__(self, id: int, name: str):\n        self.id = id\n        self.name = name\n\n    def __repr__(self) -> str:\n        return f\"%s(id={self.id}, name={self.name!r})\"\n", pascal, pascal)
	case "go":
		return fmt.Sprintf("type %s struct {\n\tID   int    `json:\"id\"`\n\tName string `json:\"name\"`\n}\n\nfunc New%s(id int, name string) *%s {\n\treturn &%s{ID: id, Name: name}\n}\n", pascal, pascal, pascal, pascal)
	case "rust":
		return fmt.Sprintf("#[derive(Debug, Clone)]\npub struct %s {\n    pub id: u64,\n    pub name: String,\n}\n\nimpl %s {\n    pub fn new(id: u64, name: impl Into<String>) -> Self {\n        Self { id, name: name.into() }\n    }\n}\n", pascal, pascal)
	case "java":
		return fmt.Sprintf("public class %s {\n    private final int id;\n    private final String name;\n\n    public %s(int id, String name) {\n        this.id = id;\n        this.name = name;\n    }\n\n    public int getId() { return id; }\n    public String getName() { return name; }\n}\n", pascal, pascal)
	case "cpp":
		return fmt.Sprintf("#include <string>\n\nclass %s {\npublic:\n    int id;\n    std::string name;\n\n    %s(int id, std::string name) : id(id), name(std::move(name)) {}\n};\n", pascal, pascal)
	case "typescript":
		return fmt.Sprintf("export class %s {\n  constructor(\n    public readonly id: number,\n    public name: string,\n  ) {}\n}\n", pascal)
	default:
		return fmt.Sprintf("export class %s {\n  constructor(id, name) {\n    this.id = id;\n    this.name = name;\n  }\n}\n", pascal)
	}
}

func tplForLoop(low, lang string) string {
	start, end := "0", "10"
	if m := regexp.MustCompile(`(\d+)\s+to\s+(\d+)`).FindStringSubmatch(low); len(m) == 3 {
		start, end = m[1], m[2]
	}
	switch lang {
	case "python":
		return fmt.Sprintf("for i in range(%s, %s + 1):\n    print(i)\n", start, end)
	case "go":
		return fmt.Sprintf("for i := %s; i <= %s; i++ {\n\tfmt.Println(i)\n}\n", start, end)
	case "rust":
		return fmt.Sprintf("for i in %s..=%s {\n    println!(\"{}\", i);\n}\n", start, end)
	case "java":
		return fmt.Sprintf("for (int i = %s; i <= %s; i++) {\n    System.out.println(i);\n}\n", start, end)
	case "cpp":
		return fmt.Sprintf("for (int i = %s; i <= %s; ++i) {\n    std::cout << i << std::endl;\n}\n", start, end)
	default:
		return fmt.Sprintf("for (let i = %s; i <= %s; i++) {\n  console.log(i);\n}\n", start, end)
	}
}

func tplWhileLoop(lang string) string {
	switch lang {
	case "python":
		return "count = 0\nwhile count < 10:\n    print(count)\n    count += 1\n"
	case "go":
		return "count := 0\nfor count < 10 {\n\tfmt.Println(count)\n\tcount++\n}\n"
	case "rust":
		return "let mut count = 0;\nwhile count < 10 {\n    println!(\"{}\", count);\n    count += 1;\n}\n"
	case "java":
		return "int count = 0;\nwhile (count < 10) {\n    System.out.println(count);\n    count++;\n}\n"
	case "cpp":
		return "int count = 0;\nwhile (count < 10) {\n    std::cout << count << std::endl;\n    ++count;\n}\n"
	default:
		return "let count = 0;\nwhile (count < 10) {\n  console.log(count);\n  count++;\n}\n"
	}
}

func tplIfElse(lang string) string {
	switch lang {
	case "python":
		return "if condition:\n    print(\"True branch\")\nelse:\n    print(\"False branch\")\n"
	case "go":
		return "if condition {\n\tfmt.Println(\"True branch\")\n} else {\n\tfmt.Println(\"False branch\")\n}\n"
	default:
		return "if (condition) {\n  console.log('True branch');\n} else {\n  console.log('False branch');\n}\n"
	}
}

func tplTryCatch(lang string) string {
	switch lang {
	case "python":
		return "try:\n    result = 10 / 2\nexcept Exception as err:\n    print(f\"Error: {err}\")\n"
	case "go":
		return "if err != nil {\n\treturn fmt.Errorf(\"operation failed: %w\", err)\n}\n"
	case "rust":
		return "match operation() {\n    Ok(val) => println!(\"Success: {:?}\", val),\n    Err(err) => eprintln!(\"Error: {}\", err),\n}\n"
	case "java":
		return "try {\n    int x = 10 / 2;\n} catch (Exception e) {\n    System.err.println(\"Error: \" + e.getMessage());\n}\n"
	case "cpp":
		return "try {\n    // Protected block\n} catch (const std::exception& e) {\n    std::cerr << \"Error: \" << e.what() << std::endl;\n}\n"
	default:
		return "try {\n  // Protected block\n} catch (error) {\n  console.error('Error:', error);\n}\n"
	}
}

func tplFactorial(lang string) string {
	switch lang {
	case "python":
		return "def factorial(n: int) -> int:\n    if n < 0:\n        raise ValueError(\"n must be non-negative\")\n    result = 1\n    for i in range(2, n + 1):\n        result *= i\n    return result\n"
	case "go":
		return "func Factorial(n int) int {\n\tif n <= 1 {\n\t\treturn 1\n\t}\n\tresult := 1\n\tfor i := 2; i <= n; i++ {\n\t\tresult *= i\n\t}\n\treturn result\n}\n"
	case "rust":
		return "fn factorial(n: u64) -> u64 {\n    (1..=n).product()\n}\n"
	case "java":
		return "public static long factorial(int n) {\n    long result = 1;\n    for (int i = 2; i <= n; i++) {\n        result *= i;\n    }\n    return result;\n}\n"
	case "cpp":
		return "long long factorial(int n) {\n    long long result = 1;\n    for (int i = 2; i <= n; ++i) result *= i;\n    return result;\n}\n"
	case "typescript":
		return "export function factorial(n: number): number {\n  if (n < 0) throw new Error('n must be non-negative');\n  let result = 1;\n  for (let i = 2; i <= n; i++) result *= i;\n  return result;\n}\n"
	default:
		return "export function factorial(n) {\n  if (n < 0) throw new Error('n must be non-negative');\n  let result = 1;\n  for (let i = 2; i <= n; i++) result *= i;\n  return result;\n}\n"
	}
}

func tplFibonacci(lang string) string {
	switch lang {
	case "python":
		return "def fibonacci(n: int) -> list[int]:\n    seq = []\n    a, b = 0, 1\n    for _ in range(n):\n        seq.append(a)\n        a, b = b, a + b\n    return seq\n"
	case "go":
		return "func Fibonacci(n int) []int {\n\tseq := make([]int, 0, n)\n\ta, b := 0, 1\n\tfor i := 0; i < n; i++ {\n\t\tseq = append(seq, a)\n\t\ta, b = b, a+b\n\t}\n\treturn seq\n}\n"
	default:
		return "export function fibonacci(n) {\n  const seq = [];\n  let a = 0, b = 1;\n  for (let i = 0; i < n; i++) {\n    seq.push(a);\n    [a, b] = [b, a + b];\n  }\n  return seq;\n}\n"
	}
}

func tplPalindrome(lang string) string {
	switch lang {
	case "python":
		return "def is_palindrome(text: str) -> bool:\n    cleaned = \"\".join(c.lower() for c in text if c.isalnum())\n    return cleaned == cleaned[::-1]\n"
	case "go":
		return "func IsPalindrome(s string) bool {\n\tr := []rune(strings.ToLower(s))\n\tfor i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {\n\t\tif r[i] != r[j] {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn true\n}\n"
	default:
		return "export function isPalindrome(text) {\n  const cleaned = text.toLowerCase().replace(/[^a-z0-9]/g, '');\n  return cleaned === cleaned.split('').reverse().join('');\n}\n"
	}
}

func tplPrime(lang string) string {
	switch lang {
	case "python":
		return "def is_prime(n: int) -> bool:\n    if n < 2:\n        return False\n    for i in range(2, int(n ** 0.5) + 1):\n        if n % i == 0:\n            return False\n    return True\n"
	case "go":
		return "func IsPrime(n int) bool {\n\tif n < 2 {\n\t\treturn false\n\t}\n\tfor i := 2; i*i <= n; i++ {\n\t\tif n%i == 0 {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn true\n}\n"
	default:
		return "export function isPrime(n) {\n  if (n < 2) return false;\n  for (let i = 2; i * i <= n; i++) {\n    if (n % i === 0) return false;\n  }\n  return true;\n}\n"
	}
}

func tplBinarySearch(lang string) string {
	switch lang {
	case "python":
		return "def binary_search(arr: list[int], target: int) -> int:\n    left, right = 0, len(arr) - 1\n    while left <= right:\n        mid = (left + right) // 2\n        if arr[mid] == target:\n            return mid\n        if arr[mid] < target:\n            left = mid + 1\n        else:\n            right = mid - 1\n    return -1\n"
	case "go":
		return "func BinarySearch(arr []int, target int) int {\n\tleft, right := 0, len(arr)-1\n\tfor left <= right {\n\t\tmid := left + (right-left)/2\n\t\tif arr[mid] == target {\n\t\t\treturn mid\n\t\t}\n\t\tif arr[mid] < target {\n\t\t\tleft = mid + 1\n\t\t} else {\n\t\t\tright = mid - 1\n\t\t}\n\t}\n\treturn -1\n}\n"
	default:
		return "export function binarySearch(arr, target) {\n  let left = 0, right = arr.length - 1;\n  while (left <= right) {\n    const mid = Math.floor((left + right) / 2);\n    if (arr[mid] === target) return mid;\n    if (arr[mid] < target) left = mid + 1;\n    else right = mid - 1;\n  }\n  return -1;\n}\n"
	}
}

func tplSort(lang string) string {
	switch lang {
	case "python":
		return "items = [5, 2, 9, 1, 5, 6]\nsorted_items = sorted(items)\nprint(sorted_items)\n"
	case "go":
		return "sort.Ints(items)\n"
	default:
		return "const sorted = [...items].sort((a, b) => a - b);\n"
	}
}

func tplWebServer(lang string) string {
	switch lang {
	case "python":
		return `from http.server import BaseHTTPRequestHandler, HTTPServer
import json

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"status": "ok", "message": "Server running"}).encode())

if __name__ == "__main__":
    print("Listening on http://127.0.0.1:8000")
    HTTPServer(("127.0.0.1", 8000), Handler).serve_forever()
`
	case "go":
		return `package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	log.Println("Listening on http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`
	default:
		return `import http from 'node:http';

const server = http.createServer((req, res) => {
  res.writeHead(200, { 'Content-Type': 'application/json' });
  res.end(JSON.stringify({ status: 'ok', url: req.url }));
});

server.listen(3000, () => {
  console.log('Server running at http://127.0.0.1:3000');
});
`
	}
}

func tplFetchAPI(lang string) string {
	switch lang {
	case "python":
		return `import urllib.request
import json

with urllib.request.urlopen("https://api.example.com/data") as response:
    data = json.loads(response.read().decode("utf-8"))
    print(data)
`
	case "go":
		return `resp, err := http.Get("https://api.example.com/data")
if err != nil {
	return err
}
defer resp.Body.Close()
`
	default:
		return `async function fetchData(url) {
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(` + "`HTTP error ${response.status}`" + `);
  }
  return response.json();
}
`
	}
}

func tplReadFile(lang string) string {
	switch lang {
	case "python":
		return `with open("data.txt", "r", encoding="utf-8") as f:
    content = f.read()
    print(content)
`
	case "go":
		return `data, err := os.ReadFile("data.txt")
if err != nil {
	return err
}
fmt.Println(string(data))
`
	default:
		return `import { readFile } from 'node:fs/promises';

const content = await readFile('data.txt', 'utf8');
console.log(content);
`
	}
}

func tplWriteFile(lang string) string {
	switch lang {
	case "python":
		return `with open("output.txt", "w", encoding="utf-8") as f:
    f.write("Hello from SpeakType\n")
`
	case "go":
		return `err := os.WriteFile("output.txt", []byte("Hello from SpeakType\n"), 0644)
if err != nil {
	return err
}
`
	default:
		return `import { writeFile } from 'node:fs/promises';

await writeFile('output.txt', 'Hello from SpeakType\n', 'utf8');
`
	}
}
