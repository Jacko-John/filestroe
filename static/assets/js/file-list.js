// 获取文件列表
function listFiles() {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  
  // 准备请求数据
  const requestData = {
    page_size: pageSize
  };
  
  // 只有当lastCreateTime不为空时才添加到请求中
  if (lastCreateTime) {
    requestData.last_create_time = lastCreateTime;
  }
  
  // 只有当lastId大于0时才添加到请求中
  if (lastId > 0) {
    requestData.last_id = lastId;
  }
  
  console.log("发送请求数据:", JSON.stringify(requestData)); // 调试信息
  
  fetch("/api/file/list", {
    method: "POST",
    headers: { 
      "Authorization": "Bearer " + token,
      "Content-Type": "application/json"
    },
    body: JSON.stringify(requestData)
  })
    .then((response) => {
      console.log("响应状态:", response.status); // 调试信息
      if (response.status === 401) {
        showMessage("错误", "登录已过期，请重新登录", "error");
        setTimeout(logout, 2000);
        return Promise.reject("未登录");
      }
      return response.json();
    })
    .then((data) => {
      console.log("接收到的数据:", data); // 调试信息
      if (data && data.code === 0 && data.data) {
        // 根据API文档，data.data应该是一个文件数组
        let files = [];
        if (Array.isArray(data.data)) {
          files = data.data;
        }
        
        currentPageFiles = files; // 保存当前页面文件数据
        const fileList = document.getElementById("fileList");
        fileList.innerHTML = "";

        if (files.length === 0) {
          const li = document.createElement("li");
          li.textContent = "暂无文件";
          li.style.textAlign = "center";
          li.style.color = "#999";
          fileList.appendChild(li);
        } else {
          files.forEach((file) => {
            const li = document.createElement("li");

            const fileInfoDiv = document.createElement("div");
            fileInfoDiv.className = "file-info";
            
            const nameDiv = document.createElement("div");
            nameDiv.className = "file-name";
            nameDiv.textContent = file.name;

            const metaDiv = document.createElement("div");
            metaDiv.className = "file-meta";
            metaDiv.textContent = `大小: ${formatFileSize(file.size)} | 上传时间: ${file.upload_at}`;

            fileInfoDiv.appendChild(nameDiv);
            fileInfoDiv.appendChild(metaDiv);

            const actionsDiv = document.createElement("div");
            actionsDiv.className = "file-actions";

            const downloadBtn = document.createElement("button");
            downloadBtn.className = "btn btn-primary";
            downloadBtn.textContent = "下载";
            downloadBtn.onclick = () => downloadFile(file.sha1, file.name);

            const renameBtn = document.createElement("button");
            renameBtn.className = "btn btn-warning";
            renameBtn.textContent = "重命名";
            renameBtn.onclick = () => renameFile(file.name, file.sha1);

            const deleteBtn = document.createElement("button");
            deleteBtn.className = "btn btn-danger";
            deleteBtn.textContent = "删除";
            deleteBtn.onclick = () => deleteFile(file.sha1, file.name);

            actionsDiv.appendChild(downloadBtn);
            actionsDiv.appendChild(renameBtn);
            actionsDiv.appendChild(deleteBtn);

            li.appendChild(fileInfoDiv);
            li.appendChild(actionsDiv);

            fileList.appendChild(li);
          });
        }
        
        // 更新分页信息
        updatePagination(files.length, files);
      } else {
        showMessage("错误", data ? data.msg : "获取文件列表失败", "error");
        // 显示错误信息，即使没有文件也应显示空状态
        const fileList = document.getElementById("fileList");
        fileList.innerHTML = "";
        const li = document.createElement("li");
        li.textContent = "获取文件列表失败: " + (data ? data.msg : "未知错误");
        li.style.textAlign = "center";
        li.style.color = "#999";
        fileList.appendChild(li);
      }
    })
    .catch((error) => {
      console.error("获取文件列表失败:", error); // 调试信息
      if (error !== "未登录") {
        showMessage("错误", "网络错误，获取文件列表失败", "error");
        // 显示错误信息
        const fileList = document.getElementById("fileList");
        fileList.innerHTML = "";
        const li = document.createElement("li");
        li.textContent = "网络错误，获取文件列表失败";
        li.style.textAlign = "center";
        li.style.color = "#999";
        fileList.appendChild(li);
      }
    });
}

// 更新分页控件
function updatePagination(fileCount, files) {
  const pagination = document.getElementById("pagination");
  const paginationInfo = document.getElementById("paginationInfo");

  pagination.innerHTML = "";
  
  // 显示分页信息
  paginationInfo.textContent = `当前页文件数: ${fileCount} 个`;
  
  // 如果当前页文件数等于页面大小，可能还有下一页
  if (fileCount === pageSize && files.length > 0) {
    // 获取最后一条记录的创建时间和ID作为下一页的起点
    const lastFile = files[files.length - 1];
    
    const nextButton = document.createElement("button");
    nextButton.className = "btn btn-primary";
    nextButton.textContent = "下一页";
    nextButton.onclick = () => {
      lastCreateTime = lastFile.upload_at;
      // 根据API文档，应该使用文件的id字段
      lastId = lastFile.id || 0;
      listFiles();
    };
    pagination.appendChild(nextButton);
  }
  
  // 如果不是第一页，显示上一页按钮
  if (lastCreateTime || lastId > 0) {
    const prevButton = document.createElement("button");
    prevButton.className = "btn btn-secondary";
    prevButton.textContent = "上一页";
    prevButton.onclick = () => {
      lastCreateTime = "";
      lastId = 0;
      listFiles();
    };
    pagination.insertBefore(prevButton, pagination.firstChild);
  }
}

// 刷新文件列表
function refreshFileList() {
  // 重置分页参数
  lastCreateTime = "";
  lastId = 0;
  listFiles();
}

// 下载文件
function downloadFile(sha1, fileName) {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  // 通过 fetch 获取 blob 并下载，带 token
  fetch(`/api/file/download?sha1=${encodeURIComponent(sha1)}&name=${encodeURIComponent(fileName)}`, {
    headers: { Authorization: "Bearer " + token },
  })
    .then((res) => {
      if (res.status === 401) {
        showMessage("错误", "登录已过期，请重新登录", "error");
        setTimeout(logout, 2000);
        return Promise.reject("未登录");
      }
      if (!res.ok) {
        return res.json().then(data => {
          throw new Error(data.msg || "下载失败");
        });
      }
      return res.blob();
    })
    .then((blob) => {
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = fileName;
      document.body.appendChild(a);
      a.click();
      a.remove();
      window.URL.revokeObjectURL(url);
      showMessage("成功", "文件下载成功", "success");
    })
    .catch((err) => {
      if (err !== "未登录") {
        showMessage("下载失败", err.message, "error");
      }
    });
}

// 重命名文件
function renameFile(oldName, sha1) {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  const newName = prompt("请输入新文件名:", oldName);
  if (newName && newName !== oldName) {
    // 使用新的JSON格式请求
    const requestData = {
      sha1: sha1,
      old_name: oldName,
      new_name: newName
    };
    
    fetch("/api/file/rename", {
      method: "POST",
      headers: { 
        "Authorization": "Bearer " + token,
        "Content-Type": "application/json"
      },
      body: JSON.stringify(requestData)
    })
      .then((response) => {
        if (response.status === 401) {
          showMessage("错误", "登录已过期，请重新登录", "error");
          setTimeout(logout, 2000);
          return Promise.reject("未登录");
        }
        return response.json();
      })
      .then((data) => {
        if (data && data.code === 0) {
          showMessage("成功", "文件重命名成功", "success");
          listFiles(); // 重命名成功后刷新当前页文件列表
        } else {
          throw new Error(data.msg || "重命名失败");
        }
      })
      .catch((error) => {
        if (error !== "未登录") {
          showMessage("重命名失败", error.message, "error");
        }
      });
  }
}

// 删除文件
function deleteFile(sha1, fileName) {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  if (confirm("确定要删除文件 '" + fileName + "' 吗？此操作不可恢复。")) {
    // 使用新的JSON格式请求
    const requestData = {
      sha1: sha1,
      name: fileName
    };
    
    fetch("/api/file/delete", {
      method: "POST",
      headers: { 
        "Authorization": "Bearer " + token,
        "Content-Type": "application/json"
      },
      body: JSON.stringify(requestData)
    })
      .then((response) => {
        if (response.status === 401) {
          showMessage("错误", "登录已过期，请重新登录", "error");
          setTimeout(logout, 2000);
          return Promise.reject("未登录");
        }
        return response.json();
      })
      .then((data) => {
        if (data && data.code === 0) {
          showMessage("成功", "文件删除成功", "success");
          listFiles(); // 删除成功后刷新当前页文件列表
        } else {
          throw new Error(data.msg || "删除失败");
        }
      })
      .catch((error) => {
        if (error !== "未登录") {
          showMessage("删除文件失败", error.message, "error");
        }
      });
  }
}