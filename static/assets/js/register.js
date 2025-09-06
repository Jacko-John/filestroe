// 初始化注册功能
function initializeRegister() {
  document.getElementById("registerForm").onsubmit = async function (e) {
    e.preventDefault();
    const username = document.getElementById("username").value.trim();
    const password = document.getElementById("password").value.trim();
    
    // 基本验证
    if (!username || !password) {
      showMessage("错误", "请填写用户名和密码", "error");
      return;
    }
    
    // 用户名长度验证
    if (username.length < 5 || username.length > 32) {
      showMessage("错误", "用户名长度应为5-32个字符", "error");
      return;
    }
    
    // 密码长度验证
    if (password.length < 8 || password.length > 64) {
      showMessage("错误", "密码长度应为8-64个字符", "error");
      return;
    }
    
    try {
      // 根据API文档，使用JSON格式发送请求
      const requestData = {
        username: username,
        password: password
      };
      
      const res = await fetch("/api/user/register", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify(requestData)
      });
      
      const data = await res.json();
      
      if (res.ok && data.code === 0) {
        showMessage("成功", "注册成功，正在跳转到登录页面...", "success");
        setTimeout(() => {
          window.location.href = "login";
        }, 1000);
      } else {
        showMessage("注册失败", data.msg || "注册失败，请稍后重试", "error");
      }
    } catch (err) {
      showMessage("错误", "网络错误，请稍后重试", "error");
    }
  };
}