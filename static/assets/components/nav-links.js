class NavLinksComponent {
  constructor(containerId, activePage) {
    this.container = document.getElementById(containerId);
    this.activePage = activePage;
    this.render();
  }

  render() {
    const links = [
      { href: "/", text: "文件列表", page: "index" },
      { href: "/upload", text: "文件上传", page: "upload" }
    ];

    let navHtml = '';
    links.forEach(link => {
      const style = this.activePage === link.page 
        ? 'style="background-color: #28a745;"' 
        : '';
      navHtml += `<a href="${link.href}" ${style}>${link.text}</a>`;
    });

    this.container.innerHTML = `
      <div class="nav-links">
        ${navHtml}
      </div>
    `;
  }
}