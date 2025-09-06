class UserInfoComponent {
  constructor(containerId) {
    this.container = document.getElementById(containerId);
    this.render();
  }

  render() {
    this.container.innerHTML = `
      <h3>用户信息</h3>
      <div class="user-info-item">
        <span class="user-info-label">用户名:</span>
        <span id="userName"></span>
      </div>
      <div class="user-info-item">
        <span class="user-info-label">邮箱:</span>
        <span id="userEmail"></span>
      </div>
      <div class="user-info-item">
        <span class="user-info-label">电话:</span>
        <span id="userPhone"></span>
      </div>
      <div class="user-info-item">
        <span class="user-info-label">注册时间:</span>
        <span id="userSignUpAt"></span>
      </div>
      <div class="user-info-item">
        <span class="user-info-label">最后活跃:</span>
        <span id="userLastActiveAt"></span>
      </div>
      <div class="user-info-item">
        <span class="user-info-label">状态:</span>
        <span id="userStatus"></span>
      </div>
      <button class="logout-btn" onclick="logout()">退出登录</button>
    `;
  }

  update(userInfo) {
    document.getElementById("userName").textContent = userInfo.name || "";
    document.getElementById("userEmail").textContent = userInfo.email || "";
    document.getElementById("userPhone").textContent = userInfo.phone || "";
    document.getElementById("userSignUpAt").textContent = userInfo.signup_at || "";
    document.getElementById("userLastActiveAt").textContent = userInfo.last_active_at || "";
    document.getElementById("userStatus").textContent = userInfo.status || "";
  }
}