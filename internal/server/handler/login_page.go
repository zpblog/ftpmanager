package handler

import "github.com/gin-gonic/gin"

const loginPageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>FTP Manager - 登录</title>
  <style>
    * { box-sizing: border-box; }
    body { font-family: system-ui, sans-serif; background: #0f1419; color: #e6edf3; padding: 2rem; max-width: 360px; margin: 4rem auto; }
    h1 { font-size: 1.25rem; margin-bottom: 1.5rem; }
    .form-group { margin-bottom: 1rem; }
    label { display: block; font-size: 0.875rem; margin-bottom: 0.25rem; color: #8b949e; }
    input { width: 100%; padding: 0.5rem 0.75rem; background: #161b22; border: 1px solid #30363d; border-radius: 6px; color: #e6edf3; font-size: 0.875rem; }
    button { width: 100%; background: #00c896; color: #0f1419; border: none; padding: 0.5rem; border-radius: 6px; font-weight: 600; cursor: pointer; }
    .error { color: #f85149; font-size: 0.875rem; margin-top: 0.5rem; }
  </style>
</head>
<body>
  <h1>FTP Manager - 登录</h1>
  <form id="form">
    <div class="form-group">
      <label>用户名</label>
      <input type="text" name="username" required>
    </div>
    <div class="form-group">
      <label>密码</label>
      <input type="password" name="password" required>
    </div>
    <div id="error" class="error"></div>
    <div style="margin-top: 1rem;">
      <button type="submit">登录</button>
    </div>
  </form>
  <script>
    document.getElementById('form').onsubmit = async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      const r = await fetch('/api/v1/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: fd.get('username'), password: fd.get('password') })
      });
      const j = await r.json();
      if (j.code === 0) {
        localStorage.setItem('token', j.data.token);
        localStorage.setItem('user', JSON.stringify(j.data.user));
        window.location.href = '/app';
      } else {
        document.getElementById('error').textContent = j.msg || '登录失败';
      }
    };
  </script>
</body>
</html>`

func (h *Handler) LoginPage(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(200, loginPageHTML)
}
