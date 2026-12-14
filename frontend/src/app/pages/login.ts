import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { Auth, errorText } from '../core/auth';

@Component({
  imports: [FormsModule, RouterLink],
  template: `
    <section class="card narrow">
      <h1>Log in</h1>
      @if (auth.notice()) { <p class="ok">{{ auth.notice() }}</p> }
      <form (ngSubmit)="submit()">
        <label>Email <input name="email" type="email" [(ngModel)]="email" required /></label>
        <label>Password <input name="password" type="password" [(ngModel)]="password" required /></label>
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        <button type="submit" [disabled]="busy()">Log in</button>
      </form>
      <p>No account? <a routerLink="/register">Register</a></p>
    </section>
  `,
})
export class LoginPage {
  protected auth = inject(Auth);
  private router = inject(Router);
  protected email = '';
  protected password = '';
  protected error = signal('');
  protected busy = signal(false);

  submit(): void {
    this.error.set('');
    this.auth.notice.set('');
    this.busy.set(true);
    this.auth.login(this.email, this.password).subscribe({
      next: () => this.router.navigate(['/tasks']),
      error: (err: HttpErrorResponse) => {
        this.error.set(errorText(err));
        this.busy.set(false);
      },
    });
  }
}
