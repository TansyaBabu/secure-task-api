import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { Auth, errorText } from '../core/auth';

@Component({
  imports: [FormsModule, RouterLink],
  template: `
    <section class="card narrow">
      <h1>Register</h1>
      <form (ngSubmit)="submit()">
        <label>Name <input name="name" [(ngModel)]="name" required /></label>
        <label>Email <input name="email" type="email" [(ngModel)]="email" required /></label>
        <label>Password (8 characters or more)
          <input name="password" type="password" [(ngModel)]="password" required />
        </label>
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        <button type="submit" [disabled]="busy()">Create account</button>
      </form>
      <p>Already registered? <a routerLink="/login">Log in</a></p>
    </section>
  `,
})
export class RegisterPage {
  private auth = inject(Auth);
  private router = inject(Router);
  protected name = '';
  protected email = '';
  protected password = '';
  protected error = signal('');
  protected busy = signal(false);

  submit(): void {
    this.error.set('');
    this.busy.set(true);
    this.auth.register(this.name, this.email, this.password).subscribe({
      next: () => {
        this.auth.notice.set('Account created. Please log in.');
        this.router.navigate(['/login']);
      },
      error: (err: HttpErrorResponse) => {
        this.error.set(errorText(err));
        this.busy.set(false);
      },
    });
  }
}
