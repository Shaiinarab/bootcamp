// Bootcamp TypeScript - htmx integration
interface Bootcamp {
  id: string;
  name: string;
  theme: string;
  status: string;
  week: string;
}

interface BootcampList {
  bootcamps: Bootcamp[];
  lastUpdated: string;
  source: string;
}

class BootcampApp {
  private bootcamps: Bootcamp[] = [];

  async init(): Promise<void> {
    console.log("Bootcamp app initializing...");
    await this.loadBootcamps();
    this.renderBootcamps();
  }

  private async loadBootcamps(): Promise<void> {
    try {
      const response = await fetch("/bootcamps.json");
      const data: BootcampList = await response.json();
      this.bootcamps = data.bootcamps;
      console.log(`Loaded ${this.bootcamps.length} bootcamps`);
    } catch (error) {
      console.error("Failed to load bootcamps:", error);
    }
  }

  private renderBootcamps(): void {
    const container = document.getElementById("bootcamp-list");
    if (!container) return;

    container.innerHTML = this.bootcamps
      .map(
        (bc) => `
        <div class="bootcamp-card" data-bootcamp-id="${bc.id}">
          <h3>${bc.name}</h3>
          <p>Theme: ${bc.theme}</p>
          <p>Status: ${bc.status}</p>
          <a href="/${bc.id}/" class="btn">View Bootcamp</a>
        </div>
      `
      )
      .join("");
  }

  // htmx event handlers
  onHtmxBeforeRequest(event: any): void {
    console.log("htmx request:", event.detail.requestConfig.url);
  }

  onHtmxAfterSwap(event: any): void {
    console.log("htmx swap complete");
  }
}

// Initialize app when DOM is ready
document.addEventListener("DOMContentLoaded", () => {
  const app = new BootcampApp();
  app.init();
});

// Export for global access
(window as any).BootcampApp = BootcampApp;
