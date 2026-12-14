import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { Auth } from '../core/auth';

interface Result {
  name: string;
  expected: number;
  actual: number;
  message: string;
}

/**
 * Sends requests straight to the API, skipping the screens, guards and interceptor,
 * to show that the backend itself refuses them.
 */
@Component({
  imports: [FormsModule],
  template: `
    <h1>Access checks</h1>
    <p>Each button calls the API directly and shows what the server answered.</p>

    <section class="card">
      <h2>Authentication</h2>
      <div class="row">
        <button (click)="noToken()">No token</button>
        <button (click)="invalidToken()">Invalid token</button>
        <button (click)="tamperedToken()">Tampered token</button>
      </div>
    </section>

    <section class="card">
      <h2>Authorization</h2>
      <div class="row">
        <button (click)="adminOperation()">Admin operation: list users</button>
      </div>
      <label>ID of a task that belongs to another user
        <input type="number" min="1" [(ngModel)]="taskId" />
      </label>
      <div class="row">
        <button (click)="otherTask()" [disabled]="!taskId">View, update and delete it</button>
      </div>
      @if (note()) { <p class="error">{{ note() }}</p> }
    </section>

    @if (results().length) {
      <div class="scroll">
        <table>
          <thead><tr><th>Check</th><th>Expected</th><th>Received</th><th>Server message</th><th>Result</th></tr></thead>
          <tbody>
            @for (r of results(); track $index) {
              <tr>
                <td>{{ r.name }}</td>
                <td>{{ r.expected }}</td>
                <td>{{ r.actual }}</td>
                <td>{{ r.message }}</td>
                <td [class]="r.actual === r.expected ? 'pass' : 'fail'">
                  {{ r.actual === r.expected ? 'Pass' : 'Fail' }}
                </td>
              </tr>
            }
          </tbody>
        </table>
      </div>
      <button class="secondary" (click)="results.set([])">Clear results</button>
    }
  `,
})
export class AccessPage {
  private auth = inject(Auth);
  protected taskId: number | null = null;
  protected results = signal<Result[]>([]);
  protected note = signal('');

  noToken() {
    return this.check('Protected endpoint without a token', 401, 'GET', '/api/tasks', null);
  }

  invalidToken() {
    return this.check('Invalid token', 401, 'GET', '/api/tasks', 'not-a-real-token');
  }

  tamperedToken() {
    return this.check('Your token with its signature changed', 401, 'GET', '/api/tasks', `${this.auth.token}x`);
  }

  adminOperation() {
    const expected = this.auth.isAdmin() ? 200 : 403;
    return this.check(`List users as ${this.auth.user()?.role}`, expected, 'GET', '/api/admin/users', this.auth.token);
  }

  async otherTask() {
    this.note.set('');
    const url = `/api/tasks/${this.taskId}`;
    const token = this.auth.token;
    if (this.auth.isAdmin()) {
      this.note.set('Admins may access every task. Log in as a normal user for this check.');
      return;
    }
    // Look first, so this check can never change one of your own tasks.
    const view = await this.send('GET', url, token);
    if (view.status !== 403) {
      this.note.set(
        view.status === 200
          ? 'That is your own task. Enter the ID of a task created by another user.'
          : `The server answered ${view.status}: ${view.message}`,
      );
      return;
    }
    this.add(`View task ${this.taskId}`, 403, view);
    const body = { title: 'Changed by another user', description: '', status: 'Completed' };
    await this.check(`Update task ${this.taskId}`, 403, 'PUT', url, token, body);
    await this.check(`Delete task ${this.taskId}`, 403, 'DELETE', url, token);
  }

  private async check(name: string, expected: number, method: string, url: string, token: string | null, body?: object) {
    this.add(name, expected, await this.send(method, url, token, body));
  }

  private add(name: string, expected: number, res: { status: number; message: string }) {
    this.results.update((all) => [...all, { name, expected, actual: res.status, message: res.message }]);
  }

  private async send(method: string, url: string, token: string | null, body?: object) {
    const headers: Record<string, string> = {};
    if (token) headers['Authorization'] = `Bearer ${token}`;
    if (body) headers['Content-Type'] = 'application/json';
    try {
      const res = await fetch(url, { method, headers, body: body && JSON.stringify(body) });
      const json = await res.json().catch(() => null);
      return { status: res.status, message: json?.error?.message ?? (res.ok ? 'Allowed' : res.statusText) };
    } catch {
      return { status: 0, message: 'Cannot reach the API' };
    }
  }
}
