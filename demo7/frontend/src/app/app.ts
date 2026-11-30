import { Component, signal } from '@angular/core';

@Component({
  selector: 'app-root',
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  readonly message = signal('');

  async loadMessage(): Promise<void> {
    try {
      const response = await fetch('/api/message');

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }

      const data = await response.json();
      this.message.set(data.message);
    } catch {
      this.message.set('请求失败，请确认 Go 服务已启动。');
    }
  }
}
