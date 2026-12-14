import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';

import { Auth, User, errorText } from '../core/auth';

@Component({
  template: `
    <h1>Users</h1>
    <p>This page is for admins only.</p>
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <div class="scroll">
      <table>
        <thead><tr><th>ID</th><th>Name</th><th>Email</th><th>Role</th><th></th></tr></thead>
        <tbody>
          @for (user of users(); track user.id) {
            <tr>
              <td>{{ user.id }}</td>
              <td>{{ user.name }}</td>
              <td>{{ user.email }}</td>
              <td><span class="badge">{{ user.role }}</span></td>
              <td>
                @if (user.id !== auth.user()?.id) {
                  <button class="secondary" (click)="toggle(user)">
                    Make {{ user.role === 'admin' ? 'user' : 'admin' }}
                  </button>
                }
              </td>
            </tr>
          }
        </tbody>
      </table>
    </div>
  `,
})
export class UsersPage {
  protected auth = inject(Auth);
  private http = inject(HttpClient);
  protected users = signal<User[]>([]);
  protected error = signal('');

  constructor() {
    this.load();
  }

  load(): void {
    this.http.get<{ data: User[] }>('/api/admin/users').subscribe({
      next: ({ data }) => this.users.set(data),
      error: (err: HttpErrorResponse) => this.error.set(errorText(err)),
    });
  }

  toggle(user: User): void {
    this.error.set('');
    const role = user.role === 'admin' ? 'user' : 'admin';
    this.http.put(`/api/admin/users/${user.id}/role`, { role }).subscribe({
      next: () => this.load(),
      error: (err: HttpErrorResponse) => this.error.set(errorText(err)),
    });
  }
}
