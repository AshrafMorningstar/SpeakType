package codeengine

import (
	"fmt"
	"strings"
)

func matchWebCode(low, raw, lang string) (string, bool) {
	isFullApp := lang == "webapp"

	// Compound multi-section website composer (e.g. "portfolio website with navbar hero and contact form").
	sectionHits := countHits(low, "navbar", "nav bar", "hero", "features", "pricing", "contact", "footer", "login", "gallery")
	if isFullApp && sectionHits >= 2 && !hasAny(low, "todo", "calculator") {
		return composeWebPage(low, raw), true
	}

	switch {
	case hasAny(low, "todo", "to do", "task list"):
		if isFullApp || hasAny(low, "app", "full", "working", "interactive") {
			return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Todo App</title>
  <style>
    * { box-sizing: border-box; font-family: system-ui, -apple-system, sans-serif; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #0f172a; color: #f8fafc; }
    .app { width: min(440px, 92vw); background: #1e293b; padding: 1.5rem; border-radius: 16px; box-shadow: 0 20px 50px rgba(0,0,0,0.4); }
    h1 { margin: 0 0 1rem; font-size: 1.4rem; }
    .row { display: flex; gap: 0.5rem; }
    input { flex: 1; padding: 0.7rem 0.9rem; border-radius: 10px; border: 1px solid #334155; background: #0f172a; color: #fff; }
    button { padding: 0.7rem 1rem; border: none; border-radius: 10px; background: #3b82f6; color: #fff; font-weight: 600; cursor: pointer; }
    ul { list-style: none; padding: 0; margin: 1rem 0 0; display: grid; gap: 0.5rem; }
    li { display: flex; justify-content: space-between; align-items: center; padding: 0.65rem 0.85rem; background: #0f172a; border-radius: 10px; }
    li.done span { text-decoration: line-through; opacity: 0.55; }
  </style>
</head>
<body>
  <main class="app">
    <h1>Tasks</h1>
    <form class="row" id="todoForm">
      <input id="todoInput" type="text" placeholder="Add a new task..." required />
      <button type="submit">Add</button>
    </form>
    <ul id="todoList"></ul>
  </main>
  <script>
    const form = document.getElementById('todoForm');
    const input = document.getElementById('todoInput');
    const list = document.getElementById('todoList');
    form.addEventListener('submit', (e) => {
      e.preventDefault();
      const text = input.value.trim();
      if (!text) return;
      const li = document.createElement('li');
      const span = document.createElement('span');
      span.textContent = text;
      span.onclick = () => li.classList.toggle('done');
      const del = document.createElement('button');
      del.textContent = 'Delete';
      del.onclick = () => li.remove();
      li.append(span, del);
      list.appendChild(li);
      input.value = '';
    });
  </script>
</body>
</html>
`, true
		}
		return `<section class="todo-widget">
  <h2>Todo List</h2>
  <form id="todoForm">
    <input type="text" id="todoInput" placeholder="Enter task..." required />
    <button type="submit">Add Task</button>
  </form>
  <ul id="todoList"></ul>
</section>
`, true

	case hasAny(low, "calculator"):
		return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Calculator</title>
  <style>
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #111827; font-family: system-ui, sans-serif; }
    .calc { width: 300px; background: #1f2937; padding: 1rem; border-radius: 16px; box-shadow: 0 18px 40px rgba(0,0,0,0.45); }
    #display { width: 100%; height: 56px; margin-bottom: 0.75rem; font-size: 1.5rem; text-align: right; padding: 0 0.75rem; border: none; border-radius: 10px; background: #030712; color: #f9fafb; }
    .keys { display: grid; grid-template-columns: repeat(4, 1fr); gap: 0.5rem; }
    button { height: 48px; border: none; border-radius: 10px; font-size: 1.1rem; font-weight: 600; background: #374151; color: #fff; cursor: pointer; }
    button.op { background: #2563eb; }
    button.eq { background: #10b981; grid-column: span 2; }
  </style>
</head>
<body>
  <div class="calc">
    <input id="display" type="text" readonly value="0" />
    <div class="keys">
      <button onclick="clearDisp()">C</button>
      <button onclick="press('/')">/</button>
      <button onclick="press('*')">*</button>
      <button onclick="back()">DEL</button>
      <button onclick="press('7')">7</button>
      <button onclick="press('8')">8</button>
      <button onclick="press('9')">9</button>
      <button class="op" onclick="press('-')">-</button>
      <button onclick="press('4')">4</button>
      <button onclick="press('5')">5</button>
      <button onclick="press('6')">6</button>
      <button class="op" onclick="press('+')">+</button>
      <button onclick="press('1')">1</button>
      <button onclick="press('2')">2</button>
      <button onclick="press('3')">3</button>
      <button onclick="press('.')">.</button>
      <button onclick="press('0')">0</button>
      <button class="eq" onclick="solve()">=</button>
    </div>
  </div>
  <script>
    const d = document.getElementById('display');
    function press(v) { d.value = d.value === '0' ? v : d.value + v; }
    function clearDisp() { d.value = '0'; }
    function back() { d.value = d.value.length > 1 ? d.value.slice(0, -1) : '0'; }
    function solve() {
      try { d.value = String(Function('"use strict";return (' + d.value + ')')()); }
      catch { d.value = 'Error'; }
    }
  </script>
</body>
</html>
`, true

	case hasAny(low, "login", "sign in"):
		if isFullApp {
			return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Sign In</title>
  <style>
    * { box-sizing: border-box; font-family: system-ui, sans-serif; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: linear-gradient(135deg, #0f172a, #1e1b4b); color: #f8fafc; }
    .card { width: min(390px, 92vw); padding: 2rem; border-radius: 16px; background: rgba(30, 41, 59, 0.9); border: 1px solid rgba(255,255,255,0.1); }
    h1 { margin: 0 0 1.25rem; font-size: 1.5rem; }
    label { display: block; margin-bottom: 0.35rem; font-size: 0.9rem; color: #cbd5e1; }
    input[type="email"], input[type="password"] { width: 100%; padding: 0.75rem; margin-bottom: 1rem; border-radius: 10px; border: 1px solid #334155; background: #0f172a; color: #fff; }
    .actions { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1.25rem; font-size: 0.875rem; }
    button { width: 100%; padding: 0.8rem; border: none; border-radius: 10px; background: #3b82f6; color: #fff; font-weight: 600; cursor: pointer; }
  </style>
</head>
<body>
  <form class="card" id="loginForm">
    <h1>Welcome Back</h1>
    <label for="email">Email Address</label>
    <input id="email" name="email" type="email" placeholder="you@example.com" required />
    <label for="password">Password</label>
    <input id="password" name="password" type="password" minlength="6" placeholder="••••••••" required />
    <div class="actions">
      <label><input type="checkbox" name="remember" /> Remember me</label>
      <a href="#forgot" style="color:#60a5fa;">Forgot password?</a>
    </div>
    <button type="submit">Sign In</button>
  </form>
</body>
</html>
`, true
		}
		return `<form class="login-form" action="/login" method="POST">
  <h2>Sign In</h2>
  <div class="form-group">
    <label for="email">Email Address</label>
    <input id="email" name="email" type="email" placeholder="you@example.com" required />
  </div>
  <div class="form-group">
    <label for="password">Password</label>
    <input id="password" name="password" type="password" minlength="6" placeholder="Enter password" required />
  </div>
  <div class="form-options">
    <label><input type="checkbox" name="remember" /> Remember me</label>
    <a href="/forgot-password">Forgot password?</a>
  </div>
  <button type="submit">Sign In</button>
</form>
`, true

	case hasAny(low, "signup", "register", "registration"):
		return `<form class="signup-form" action="/register" method="POST">
  <h2>Create Account</h2>
  <div class="form-group">
    <label for="fullName">Full Name</label>
    <input id="fullName" name="fullName" type="text" placeholder="Your full name" required />
  </div>
  <div class="form-group">
    <label for="email">Email Address</label>
    <input id="email" name="email" type="email" placeholder="you@example.com" required />
  </div>
  <div class="form-group">
    <label for="password">Password</label>
    <input id="password" name="password" type="password" minlength="8" required />
  </div>
  <div class="form-group">
    <label for="confirmPassword">Confirm Password</label>
    <input id="confirmPassword" name="confirmPassword" type="password" minlength="8" required />
  </div>
  <button type="submit">Create Account</button>
</form>
`, true

	case hasAny(low, "contact form", "feedback form"):
		return `<form class="contact-form" action="/contact" method="POST">
  <h2>Contact Us</h2>
  <label for="name">Name</label>
  <input id="name" name="name" type="text" required />
  <label for="email">Email</label>
  <input id="email" name="email" type="email" required />
  <label for="subject">Subject</label>
  <input id="subject" name="subject" type="text" required />
  <label for="message">Message</label>
  <textarea id="message" name="message" rows="5" required></textarea>
  <button type="submit">Send Message</button>
</form>
`, true

	case hasAny(low, "pricing"):
		return `<section class="pricing-grid">
  <article class="plan">
    <h3>Starter</h3>
    <p class="price">$0<span>/mo</span></p>
    <ul><li>Core features</li><li>Community support</li></ul>
    <button type="button">Get Started</button>
  </article>
  <article class="plan featured">
    <h3>Pro</h3>
    <p class="price">$19<span>/mo</span></p>
    <ul><li>Unlimited projects</li><li>Priority support</li></ul>
    <button type="button">Upgrade</button>
  </article>
  <article class="plan">
    <h3>Team</h3>
    <p class="price">$49<span>/mo</span></p>
    <ul><li>Team collaboration</li><li>SSO &amp; Audit logs</li></ul>
    <button type="button">Contact Sales</button>
  </article>
</section>
`, true

	case hasAny(low, "gallery", "image gallery"):
		return `<section class="gallery-grid" aria-label="Image Gallery">
  <figure><img src="https://picsum.photos/400/280?1" alt="Gallery item 1" /><figcaption>Item 1</figcaption></figure>
  <figure><img src="https://picsum.photos/400/280?2" alt="Gallery item 2" /><figcaption>Item 2</figcaption></figure>
  <figure><img src="https://picsum.photos/400/280?3" alt="Gallery item 3" /><figcaption>Item 3</figcaption></figure>
  <figure><img src="https://picsum.photos/400/280?4" alt="Gallery item 4" /><figcaption>Item 4</figcaption></figure>
</section>
`, true

	case hasAny(low, "navbar", "navigation", "header"):
		return `<header class="site-header">
  <nav class="navbar" aria-label="Main navigation">
    <a href="/" class="brand">BrandLogo</a>
    <ul class="nav-links">
      <li><a href="#home">Home</a></li>
      <li><a href="#features">Features</a></li>
      <li><a href="#pricing">Pricing</a></li>
      <li><a href="#contact">Contact</a></li>
    </ul>
    <a href="#get-started" class="nav-cta">Get Started</a>
  </nav>
</header>
`, true

	case hasAny(low, "hero", "landing page", "portfolio", "website"):
		return composeWebPage(low, raw), true

	case hasAny(low, "card", "product card", "profile card"):
		return `<article class="card">
  <img src="https://via.placeholder.com/400x220" alt="Card preview" class="card-img" />
  <div class="card-body">
    <span class="card-badge">Featured</span>
    <h3 class="card-title">Card Title</h3>
    <p class="card-text">Brief description of the item or feature goes here.</p>
    <button type="button" class="card-btn">Learn More</button>
  </div>
</article>
`, true

	case hasAny(low, "table", "data table"):
		return `<table class="data-table">
  <thead>
    <tr>
      <th>ID</th>
      <th>Name</th>
      <th>Email</th>
      <th>Status</th>
    </tr>
  </thead>
  <tbody>
    <tr><td>1</td><td>Ayesha Khan</td><td>ayesha@example.com</td><td>Active</td></tr>
    <tr><td>2</td><td>Rahul Sharma</td><td>rahul@example.com</td><td>Active</td></tr>
  </tbody>
</table>
`, true

	case hasAny(low, "modal", "dialog", "popup"):
		return `<dialog id="appModal" class="modal">
  <div class="modal-content">
    <header class="modal-header">
      <h3>Confirmation</h3>
      <button type="button" onclick="document.getElementById('appModal').close()" aria-label="Close">&times;</button>
    </header>
    <p>Are you sure you want to proceed with this action?</p>
    <footer class="modal-footer">
      <button type="button" onclick="document.getElementById('appModal').close()">Cancel</button>
      <button type="button" class="primary">Confirm</button>
    </footer>
  </div>
</dialog>
`, true

	case hasAny(low, "boilerplate", "html page", "basic website", "starter", "html5", "empty page"):
		return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Document</title>
  <link rel="stylesheet" href="styles.css" />
</head>
<body>
  <header><h1>Welcome</h1></header>
  <main><p>Start building your page here.</p></main>
  <footer><p>&copy; 2026</p></footer>
  <script src="app.js"></script>
</body>
</html>
`, true
	}
	return "", false
}

func composeWebPage(low, raw string) string {
	var sections strings.Builder

	sections.WriteString(`  <header class="nav-header">
    <strong>MyBrand</strong>
    <nav>
      <a href="#features">Features</a>
      <a href="#contact">Contact</a>
    </nav>
  </header>
  <main>
    <section class="hero">
      <h1>Modern Web Experience</h1>
      <p>Clean, responsive layout built from your spoken objective.</p>
      <a href="#features" class="btn">Get Started</a>
    </section>
    <section id="features" class="features">
      <article class="card"><h3>Fast</h3><p>Lightweight markup and instant rendering.</p></article>
      <article class="card"><h3>Responsive</h3><p>Adapts cleanly to desktop and mobile.</p></article>
      <article class="card"><h3>Accessible</h3><p>Semantic HTML5 landmarks and clear contrast.</p></article>
    </section>`)

	if hasAny(low, "pricing") {
		sections.WriteString(`
    <section id="pricing" class="features">
      <article class="card"><h3>Free</h3><p>$0/mo — Starter plan</p></article>
      <article class="card"><h3>Pro</h3><p>$19/mo — Full access</p></article>
    </section>`)
	}
	if hasAny(low, "contact") {
		sections.WriteString(`
    <section id="contact" class="contact">
      <h2>Contact Us</h2>
      <form onsubmit="event.preventDefault(); alert('Message sent!');">
        <input type="text" placeholder="Your Name" required />
        <input type="email" placeholder="Email Address" required />
        <textarea rows="4" placeholder="Your message..." required></textarea>
        <button type="submit" class="btn">Send Message</button>
      </form>
    </section>`)
	}

	sections.WriteString(`
  </main>
  <footer class="footer">&copy; 2026 MyBrand. All rights reserved.</footer>`)

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Modern Website</title>
  <style>
    * { box-sizing: border-box; font-family: system-ui, sans-serif; }
    body { margin: 0; background: #090d16; color: #f8fafc; }
    .nav-header { display: flex; justify-content: space-between; align-items: center; padding: 1.25rem 6%%; border-bottom: 1px solid rgba(255,255,255,0.08); }
    nav a { color: #cbd5e1; text-decoration: none; margin-left: 1.5rem; }
    .hero { text-align: center; padding: 5rem 6%% 3.5rem; max-width: 820px; margin: 0 auto; }
    .hero h1 { font-size: clamp(2.1rem, 5vw, 3.4rem); margin-bottom: 1rem; }
    .hero p { color: #94a3b8; font-size: 1.1rem; margin-bottom: 1.75rem; }
    .btn { display: inline-block; padding: 0.85rem 1.6rem; border: none; border-radius: 999px; background: #3b82f6; color: #fff; text-decoration: none; font-weight: 600; cursor: pointer; }
    .features { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 1.25rem; padding: 2rem 6%%; }
    .card { padding: 1.5rem; border-radius: 14px; background: #111827; border: 1px solid rgba(255,255,255,0.08); }
    .contact { max-width: 560px; margin: 2rem auto 4rem; padding: 0 1.25rem; }
    .contact form { display: grid; gap: 0.75rem; }
    .contact input, .contact textarea { padding: 0.75rem; border-radius: 10px; border: 1px solid #334155; background: #111827; color: #fff; }
    .footer { text-align: center; padding: 1.5rem; color: #64748b; border-top: 1px solid rgba(255,255,255,0.08); }
  </style>
</head>
<body>
%s
</body>
</html>
`, sections.String())
}

func matchCSSCode(low, raw string) (string, bool) {
	switch {
	case hasAny(low, "flex", "center div", "center"):
		return `.center-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  gap: 1rem;
}
`, true
	case hasAny(low, "grid"):
		return `.responsive-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 1.5rem;
  width: 100%;
}
`, true
	case hasAny(low, "glass", "glassmorphism"):
		return `.glass-card {
  background: rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 16px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.25);
  padding: 1.5rem;
}
`, true
	case hasAny(low, "spinner", "loader", "loading"):
		return `.spinner {
  width: 40px;
  height: 40px;
  border: 4px solid rgba(255, 255, 255, 0.2);
  border-top-color: #3b82f6;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
`, true
	case hasAny(low, "button", "btn"):
		return `.btn-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, #3b82f6, #6366f1);
  color: #ffffff;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.15s ease, box-shadow 0.2s ease;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(59, 130, 246, 0.35);
}
`, true
	case hasAny(low, "reset", "normalize"):
		return `*, *::before, *::after {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

body {
  font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}
`, true
	case hasAny(low, "animation", "keyframes", "fade"):
		return `@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}

.animate-fade-in {
  animation: fadeInUp 0.4s ease-out forwards;
}
`, true
	case hasAny(low, "media query", "responsive", "mobile"):
		return `@media (max-width: 768px) {
  .container {
    padding: 1rem;
    flex-direction: column;
  }
}
`, true
	case hasAny(low, "dark theme", "dark mode"):
		return `:root {
  --bg-primary: #0b0f19;
  --bg-surface: #131b2e;
  --text-primary: #f8fafc;
  --text-muted: #94a3b8;
  --accent: #3b82f6;
}

body {
  background-color: var(--bg-primary);
  color: var(--text-primary);
}
`, true
	}
	return "", false
}

func matchSQLCode(low, raw string) (string, bool) {
	table := toSnakeCase(extractIdentifier(low, "table ", "users"))
	if table == "run_task" {
		table = "users"
	}
	switch {
	case hasAny(low, "create table"):
		return fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`, table), true
	case hasAny(low, "insert"):
		return fmt.Sprintf(`INSERT INTO %s (name, email, is_active)
VALUES ('Alice', 'alice@example.com', TRUE);
`, table), true
	case hasAny(low, "update"):
		return fmt.Sprintf(`UPDATE %s
SET is_active = FALSE
WHERE id = 1;
`, table), true
	case hasAny(low, "delete"):
		return fmt.Sprintf(`DELETE FROM %s
WHERE id = 1;
`, table), true
	case hasAny(low, "join"):
		return `SELECT u.id, u.name, o.id AS order_id, o.total
FROM users u
INNER JOIN orders o ON o.user_id = u.id
ORDER BY o.created_at DESC;
`, true
	case hasAny(low, "select", "fetch", "get all"):
		return fmt.Sprintf(`SELECT id, name, email, created_at
FROM %s
WHERE is_active = TRUE
ORDER BY created_at DESC
LIMIT 50;
`, table), true
	}
	return "", false
}

func matchShellCode(low, raw string) (string, bool) {
	switch {
	case hasAny(low, "git commit", "git push", "push code"):
		return `git add -A
git commit -m "Update project changes"
git push origin main
`, true
	case hasAny(low, "find file", "search file"):
		return `find . -type f -name "*.js"
`, true
	case hasAny(low, "kill port"):
		return `Get-NetTCPConnection -LocalPort 3000 | ForEach-Object { Stop-Process -Id $_.OwningProcess -Force }
`, true
	case hasAny(low, "backup"):
		return `tar -czf "backup-$(date +%Y%m%d).tar.gz" ./src
`, true
	}
	return fmt.Sprintf("# %s\necho %q\n", raw, strings.TrimSpace(raw)), true
}
