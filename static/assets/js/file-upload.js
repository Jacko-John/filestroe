// 设置上传区域事件
function setupUploadArea() {
  const uploadArea = document.getElementById("uploadArea");
  const fileInput = document.getElementById("fileInput");
  const selectFileBtn = document.getElementById("selectFileBtn");

  // 点击选择文件按钮时触发文件选择
  selectFileBtn.addEventListener("click", () => {
    fileInput.click();
  });

  // 文件选择变化时更新显示
  fileInput.addEventListener("change", () => {
    if (fileInput.files.length > 0) {
      uploadArea.querySelector("p").textContent = `已选择: ${fileInput.files[0].name}`;
    } else {
      uploadArea.querySelector("p").textContent = "拖拽文件到此处或点击选择文件";
    }
  });

  // 拖拽事件处理
  uploadArea.addEventListener("dragover", (e) => {
    e.preventDefault();
    uploadArea.classList.add("dragover");
  });

  uploadArea.addEventListener("dragleave", () => {
    uploadArea.classList.remove("dragover");
  });

  uploadArea.addEventListener("drop", (e) => {
    e.preventDefault();
    uploadArea.classList.remove("dragover");

    if (e.dataTransfer.files.length) {
      fileInput.files = e.dataTransfer.files;
      uploadArea.querySelector("p").textContent = `已选择: ${fileInput.files[0].name}`;
    }
  });
}

// 计算文件SHA1值 - 使用 hash-wasm 库
async function calculateSHA1(file) {
  // 检查 hashwasm 库是否已加载
  if (typeof hashwasm === "undefined") {
    throw new Error("hash-wasm library is not loaded. Please check network connection and try again.");
  }
  
  try {
    // 等待 hashwasm 库准备就绪
    if (hashwasm.ready) {
      await hashwasm.ready;
    }
    
    // 使用 hash-wasm 库的 createSHA1 方法
    const sha1 = await hashwasm.createSHA1();
    sha1.init();
    
    // 创建文件分块读取器
    const chunkSize = 64 * 1024; // 64KB chunks
    let offset = 0;
    
    // 分块处理文件以节省内存
    while (offset < file.size) {
      const slice = file.slice(offset, offset + chunkSize);
      const buffer = await slice.arrayBuffer();
      sha1.update(new Uint8Array(buffer));
      offset += chunkSize;
    }
    
    // 完成计算并返回十六进制结果
    return sha1.digest('hex');
  } catch (error) {
    console.error("SHA1 calculation error:", error);
    // 如果 hash-wasm 出错，回退到 JavaScript 实现
    console.log("Falling back to JavaScript SHA1 implementation");
    return fallbackCalculateSHA1(file);
  }
}

// 回退的SHA1计算方法
function fallbackCalculateSHA1(file) {
  console.log("using sha1.js")
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = function (e) {
      const buffer = e.target.result;
      // 使用sha1库计算真实的SHA1值
      const hash = sha1(buffer);
      resolve(hash);
    };
    reader.onerror = reject;
    reader.readAsArrayBuffer(file);
  });
}

// 秒传文件
function fastUploadFile() {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  const fileInput = document.getElementById("fileInput");
  const file = fileInput.files[0];
  if (!file) {
    showMessage("提示", "请选择一个文件", "error");
    return;
  }

  // 显示处理中状态
  const progressContainer = document.getElementById("progressContainer");
  const progressBar = document.getElementById("progressBar");
  progressContainer.style.display = "block";
  progressBar.style.width = "100%";
  progressBar.textContent = "计算文件指纹...";

  // 计算文件SHA1
  calculateSHA1(file).then(sha1 => {
    // 更新进度显示
    progressBar.textContent = "秒传中...";

    // 发送秒传请求
    const requestData = {
      sha1: sha1,
      name: file.name
    };

    fetch("/api/file/fast_upload", {
      method: "POST",
      headers: {
        "Authorization": "Bearer " + token,
        "Content-Type": "application/json"
      },
      body: JSON.stringify(requestData)
    })
      .then(response => response.json())
      .then(data => {
        if (data.code === 0) {
          showMessage("成功", "文件秒传成功", "success");
          fileInput.value = "";
          document.getElementById("uploadArea").querySelector("p").textContent = "拖拽文件到此处或点击选择文件";
        } else if (data.code === 10005) {
          // 文件未找到，提示用户进行普通上传
          showMessage("提示", "文件不存在，可选择普通上传", "warning");
        } else {
          showMessage("秒传失败", data.msg, "error");
        }
      })
      .catch(error => {
        showMessage("秒传失败", error.message, "error");
      })
      .finally(() => {
        // 隐藏进度条
        setTimeout(() => {
          progressContainer.style.display = "none";
        }, 1000);
      });
  }).catch(error => {
    showMessage("处理失败", error.message, "error");
    progressContainer.style.display = "none";
  });
}

// 上传文件
function uploadFile() {
  const token = localStorage.getItem("token");
  if (!token) {
    window.location.href = "/login";
    return;
  }
  const fileInput = document.getElementById("fileInput");
  const file = fileInput.files[0];
  if (!file) {
    showMessage("提示", "请选择一个文件", "error");
    return;
  }

  // 显示进度条
  const progressContainer = document.getElementById("progressContainer");
  const progressBar = document.getElementById("progressBar");
  progressContainer.style.display = "block";
  progressBar.style.width = "0%";
  progressBar.textContent = "0%";

  const formData = new FormData();
  formData.append("file", file);

  const xhr = new XMLHttpRequest();
  xhr.open("POST", "/api/file/upload");
  xhr.setRequestHeader("Authorization", "Bearer " + token);

  // 监听上传进度
  xhr.upload.addEventListener("progress", function (e) {
    if (e.lengthComputable) {
      const percentComplete = (e.loaded / e.total) * 100;
      progressBar.style.width = percentComplete + "%";
      progressBar.textContent = Math.round(percentComplete) + "%";
    }
  });

  // 处理上传完成
  xhr.addEventListener("load", function () {
    if (xhr.status === 200) {
      const response = JSON.parse(xhr.responseText);
      if (response.code === 0) {
        showMessage("成功", "文件上传成功", "success");
        fileInput.value = "";
        document.getElementById("uploadArea").querySelector("p").textContent = "拖拽文件到此处或点击选择文件";
      } else {
        showMessage("上传失败", response.msg, "error");
      }
    } else {
      showMessage("上传失败", "HTTP错误: " + xhr.statusText, "error");
    }
    // 隐藏进度条
    setTimeout(() => {
      progressContainer.style.display = "none";
    }, 1000);
  });

  // 处理上传错误
  xhr.addEventListener("error", function () {
    showMessage("上传失败", "网络错误，请稍后重试", "error");
    progressContainer.style.display = "none";
  });

  xhr.send(formData);
}

// 绑定按钮事件
function bindButtonEvents() {
  const uploadBtn = document.getElementById("uploadBtn");
  const fastUploadBtn = document.getElementById("instantUploadBtn");

  if (uploadBtn) {
    uploadBtn.addEventListener("click", uploadFile);
  }

  if (fastUploadBtn) {
    fastUploadBtn.addEventListener("click", fastUploadFile);
  }
}

// 在文件加载时直接绑定按钮事件
bindButtonEvents();