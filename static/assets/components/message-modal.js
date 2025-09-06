class MessageModalComponent {
  constructor(containerId) {
    this.container = document.getElementById(containerId);
    this.render();
    this.setupEvents();
  }

  render() {
    this.container.innerHTML = `
      <div id="messageModal" class="modal">
        <div class="modal-content">
          <div class="modal-header">
            <h3 id="messageModalTitle">提示</h3>
            <span class="close" onclick="closeMessageModal()">&times;</span>
          </div>
          <div class="modal-body">
            <p id="messageModalText"></p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-primary" onclick="closeMessageModal()">确定</button>
          </div>
        </div>
      </div>
    `;
  }

  setupEvents() {
    // 点击弹窗外部关闭弹窗
    window.onclick = (event) => {
      const modal = document.getElementById("messageModal");
      if (event.target == modal) {
        modal.style.display = "none";
      }
    };
  }
}