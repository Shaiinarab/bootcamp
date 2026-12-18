"use strict";
class BootcampApp {
    bootcamps = [];
    async init() {
        console.log("Bootcamp app initializing...");
        await this.loadBootcamps();
        this.renderBootcamps();
    }
    async loadBootcamps() {
        try {
            const response = await fetch("/bootcamps.json");
            const data = await response.json();
            this.bootcamps = data.bootcamps;
            console.log(`Loaded ${this.bootcamps.length} bootcamps`);
        }
        catch (error) {
            console.error("Failed to load bootcamps:", error);
        }
    }
    renderBootcamps() {
        const container = document.getElementById("bootcamp-list");
        if (!container)
            return;
        container.innerHTML = this.bootcamps
            .map((bc) => `
        <div class="bootcamp-card" data-bootcamp-id="${bc.id}">
          <h3>${bc.name}</h3>
          <p>Theme: ${bc.theme}</p>
          <p>Status: ${bc.status}</p>
          <a href="/${bc.id}/" class="btn">View Bootcamp</a>
        </div>
      `)
            .join("");
    }
    // htmx event handlers
    onHtmxBeforeRequest(event) {
        console.log("htmx request:", event.detail.requestConfig.url);
    }
    onHtmxAfterSwap(event) {
        console.log("htmx swap complete");
    }
}
// Initialize app when DOM is ready
document.addEventListener("DOMContentLoaded", () => {
    const app = new BootcampApp();
    app.init();
});
// Export for global access
window.BootcampApp = BootcampApp;
//# sourceMappingURL=main.js.map