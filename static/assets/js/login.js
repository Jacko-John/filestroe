// 初始化登录功能
function initializeLogin() {
  document.getElementById("loginForm").onsubmit = async function (e) {
    e.preventDefault();
    const username = document.getElementById("username").value.trim();
    const password = document.getElementById("password").value.trim();
    
    // 基本验证
    if (!username || !password) {
      showMessage("错误", "请填写用户名和密码", "error");
      return;
    }
    
    try {
      // 根据API文档，使用JSON格式发送请求
      const requestData = {
        username: username,
        password: password
      };
      
      const res = await fetch("/api/user/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify(requestData)
      });
      
      const data = await res.json();
      
      if (res.ok && data.code === 0) {
        localStorage.setItem("token", data.data.token);
        showMessage("成功", "登录成功，正在跳转...", "success");
        setTimeout(() => {
          window.location.href = "/";
        }, 1000);
      } else {
        showMessage("登录失败", data.msg || "登录失败，请检查用户名和密码", "error");
      }
    } catch (err) {
      showMessage("错误", "网络错误，请稍后重试", "error");
    }
  };
}