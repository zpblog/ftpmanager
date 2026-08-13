package handler

const setupPageHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>FTP Manager - 初始配置</title>
  <style>
    * { box-sizing: border-box; }
    body { font-family: system-ui, sans-serif; background: #0f1419; color: #e6edf3; padding: 2rem; max-width: 480px; margin: 0 auto; }
    h1 { font-size: 1.25rem; margin-bottom: 1.5rem; }
    .form-group { margin-bottom: 1rem; }
    label { display: block; font-size: 0.875rem; margin-bottom: 0.25rem; color: #8b949e; }
    input { width: 100%; padding: 0.5rem 0.75rem; background: #161b22; border: 1px solid #30363d; border-radius: 6px; color: #e6edf3; font-size: 0.875rem; }
    input:focus { outline: none; border-color: #00c896; }
    .hint { font-size: 0.75rem; color: #6e7681; margin-top: 0.25rem; }
    button { background: #00c896; color: #0f1419; border: none; padding: 0.5rem 1.5rem; border-radius: 6px; font-weight: 600; cursor: pointer; }
    button:hover { opacity: 0.9; }
    .error { color: #f85149; font-size: 0.875rem; margin-top: 0.5rem; }
  </style>
</head>
<body>
  <h1>FTP Manager - 初始配置</h1>
  <form id="form">
    <div class="form-group">
      <label>数据库地址</label>
      <input type="text" name="db_host" placeholder="127.0.0.1:3306" required>
      <div class="hint">MySQL host:port</div>
    </div>
    <div class="form-group">
      <label>数据库用户名</label>
      <input type="text" name="db_user" placeholder="root" required>
    </div>
    <div class="form-group">
      <label>数据库密码</label>
      <input type="password" name="db_password" placeholder="">
    </div>
    <div class="form-group">
      <label>数据库名</label>
      <input type="text" name="db_name" value="ftpmanager" required>
      <div class="hint">不存在则自动创建</div>
    </div>
    <div class="form-group">
      <label>监听端口</label>
      <input type="number" name="port" value="8021" min="1" max="65535">
    </div>
    <div class="form-group">
      <label>超级管理员账号</label>
      <input type="text" name="admin_user" placeholder="admin" required>
    </div>
    <div class="form-group">
      <label>超级管理员密码</label>
      <input type="password" name="admin_pass" placeholder="至少6位" required minlength="6">
    </div>
    <div class="form-group">
      <label>JWT 密钥（可选，留空自动生成）</label>
      <input type="text" name="jwt_secret" placeholder="">
    </div>
    <div class="form-group">
      <label>加密密钥 64位hex（可选，留空自动生成）</label>
      <input type="text" name="encrypt_key" placeholder="">
    </div>
    <div id="error" class="error"></div>
    <div style="margin-top: 1.5rem;">
      <button type="submit">完成配置</button>
    </div>
  </form>
  <script>
    document.getElementById('form').onsubmit = async (e) => {
      e.preventDefault();
      const fd = new FormData(e.target);
      const data = {
        db_host: fd.get('db_host') || '127.0.0.1:3306',
        db_user: fd.get('db_user') || 'root',
        db_password: fd.get('db_password') || '',
        db_name: fd.get('db_name') || 'ftpmanager',
        port: parseInt(fd.get('port')) || 8021,
        admin_user: fd.get('admin_user') || 'admin',
        admin_pass: fd.get('admin_pass'),
        jwt_secret: fd.get('jwt_secret') || '',
        encrypt_key: fd.get('encrypt_key') || ''
      };
      document.getElementById('error').textContent = '';
      try {
        const r = await fetch('/api/setup', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(data)
        });
        const j = await r.json();
        if (j.code === 0) {
          alert(j.data.message || '配置完成！请重启 FTP Manager 服务后访问登录页');
        } else {
          document.getElementById('error').textContent = j.msg || '配置失败';
        }
      } catch (err) {
        document.getElementById('error').textContent = err.message || '请求失败';
      }
    };
  </script>
</body>
</html>`
