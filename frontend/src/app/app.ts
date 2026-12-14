import { Component, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

import { Auth } from './core/auth';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <header>
      <strong>Secure Task Manager</strong>
      @if (auth.user(); as user) {
        <nav>
          <a routerLink="/tasks" routerLinkActive="active">Tasks</a>
          @if (auth.isAdmin()) {
            <a routerLink="/users" routerLinkActive="active">Users</a>
          }
          <a routerLink="/access" routerLinkActive="active">Access checks</a>
        </nav>
        <span class="who">{{ user.name }} <span class="badge">{{ user.role }}</span></span>
        <button class="secondary" (click)="auth.logout()">Log out</button>
      }
    </header>
    <main><router-outlet /></main>
  `,
})
export class App {
  protected auth = inject(Auth);

  constructor() {
    this.auth.refresh();
  }
}
