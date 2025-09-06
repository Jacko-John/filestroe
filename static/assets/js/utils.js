// 显示消息弹窗
function showMessage(title, message, type) {
  const modal = document.getElementById("messageModal");
  const titleElement = document.getElementById("messageModalTitle");
  const textElement = document.getElementById("messageModalText");
  
  titleElement.textContent = title;
  textElement.textContent = message;
  
  // 根据消息类型设置样式
  textElement.className = "";
  if (type === "error") {
    textElement.classList.add("error");
  } else if (type === "success") {
    textElement.classList.add("success");
  } else if (type === "warning") {
    textElement.classList.add("warning");
  }
  
  modal.style.display = "block";
}

// 关闭消息弹窗
function closeMessageModal() {
  document.getElementById("messageModal").style.display = "none";
}

// 格式化文件大小显示
function formatFileSize(bytes) {
  if (bytes === undefined || bytes === null) return '未知大小';
  if (bytes === 0) return '0 Bytes';
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// 点击弹窗外部关闭弹窗
function setupModalCloseEvent() {
  window.onclick = function(event) {
    const modal = document.getElementById("messageModal");
    if (event.target == modal) {
      modal.style.display = "none";
    }
  }
}

// 退出登录
function logout() {
  localStorage.removeItem("token");
  window.location.href = "/login";
}

// 检查登录状态
function checkLogin() {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return false;
  }
  return true;
}

// 获取用户信息
function getUserInfo(callback) {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  
  // 获取用户信息
  fetch("/api/user/info", {
    headers: { Authorization: "Bearer " + token },
  })
    .then((res) => res.json())
    .then((data) => {
      if (data && data.code === 0 && data.data) {
        callback(data.data);
      } else {
        showMessage("错误", data.msg || "获取用户信息失败", "error");
        setTimeout(logout, 2000);
      }
    })
    .catch((error) => {
      console.error("获取用户信息失败:", error);
      showMessage("错误", "网络错误，无法获取用户信息", "error");
      setTimeout(logout, 2000);
    });
}