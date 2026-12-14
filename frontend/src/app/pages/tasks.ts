import { DatePipe } from '@angular/common';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import { Auth, User, errorText } from '../core/auth';

const STATUSES = ['Pending', 'In Progress', 'Completed'];

interface Task {
  id: number;
  title: string;
  description: string;
  status: string;
  created_by: number;
  created_at: string;
}

@Component({
  imports: [FormsModule, DatePipe],
  template: `
    <h1>{{ auth.isAdmin() ? 'All tasks' : 'My tasks' }}</h1>

    <section class="card">
      <h2>{{ editingId() ? 'Edit task #' + editingId() : 'New task' }}</h2>
      <form (ngSubmit)="save()">
        <label>Title <input name="title" [(ngModel)]="title" maxlength="150" required /></label>
        <label>Description <textarea name="description" [(ngModel)]="description" maxlength="2000"></textarea></label>
        <label>Status
          <select name="status" [(ngModel)]="status">
            @for (s of statuses; track s) { <option [value]="s">{{ s }}</option> }
          </select>
        </label>
        <div class="row">
          <button type="submit">{{ editingId() ? 'Save changes' : 'Add task' }}</button>
          @if (editingId()) { <button type="button" class="secondary" (click)="reset()">Cancel</button> }
        </div>
      </form>
    </section>

    @if (message()) { <p class="ok" role="status">{{ message() }}</p> }
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }

    <label class="filter">Show
      <select [ngModel]="filter()" (ngModelChange)="filter.set($event)">
        <option value="">All statuses</option>
        @for (s of statuses; track s) { <option [value]="s">{{ s }}</option> }
      </select>
    </label>

    <div class="scroll">
      <table>
        <thead>
          <tr><th>ID</th><th>Title</th><th>Status</th><th>Created by</th><th>Created at</th><th></th></tr>
        </thead>
        <tbody>
          @for (task of visible(); track task.id) {
            <tr>
              <td>{{ task.id }}</td>
              <td><strong>{{ task.title }}</strong><br /><small>{{ task.description }}</small></td>
              <td>{{ task.status }}</td>
              <td>{{ creator(task.created_by) }}</td>
              <td>{{ task.created_at | date: 'dd MMM, HH:mm' }}</td>
              <td>
                <div class="row nowrap">
                <button class="secondary" (click)="edit(task)">Edit</button>
                @if (deletingId() === task.id) {
                  <button class="danger" (click)="remove(task.id)">Confirm delete</button>
                } @else {
                  <button class="secondary" (click)="deletingId.set(task.id)">Delete</button>
                }
                </div>
              </td>
            </tr>
          } @empty {
            <tr><td colspan="6">No tasks to show.</td></tr>
          }
        </tbody>
      </table>
    </div>
  `,
})
export class TasksPage {
  protected auth = inject(Auth);
  private http = inject(HttpClient);
  protected statuses = STATUSES;

  private tasks = signal<Task[]>([]);
  private names = signal(new Map<number, string>());
  protected filter = signal('');
  protected visible = computed(() => this.tasks().filter((t) => !this.filter() || t.status === this.filter()));

  protected editingId = signal<number | null>(null);
  protected deletingId = signal<number | null>(null);
  protected message = signal('');
  protected error = signal('');
  protected title = '';
  protected description = '';
  protected status = STATUSES[0];

  constructor() {
    this.load();
    // Only an admin may list users; it is used to show creator names.
    if (this.auth.isAdmin()) {
      this.http.get<{ data: User[] }>('/api/admin/users').subscribe({
        next: ({ data }) => this.names.set(new Map(data.map((u) => [u.id, u.name]))),
        error: (err) => this.fail(err),
      });
    }
  }

  creator(id: number): string {
    if (id === this.auth.user()?.id) return 'You';
    return this.names().get(id) ?? `User #${id}`;
  }

  load(): void {
    this.http.get<{ data: Task[] }>('/api/tasks').subscribe({
      next: ({ data }) => this.tasks.set(data),
      error: (err) => this.fail(err),
    });
  }

  edit(task: Task): void {
    this.editingId.set(task.id);
    this.title = task.title;
    this.description = task.description;
    this.status = task.status;
    window.scrollTo({ top: 0 });
  }

  reset(): void {
    this.editingId.set(null);
    this.title = '';
    this.description = '';
    this.status = STATUSES[0];
  }

  save(): void {
    this.clear();
    const id = this.editingId();
    const body = { title: this.title, description: this.description, status: this.status };
    const request = id ? this.http.put(`/api/tasks/${id}`, body) : this.http.post('/api/tasks', body);
    request.subscribe({
      next: () => {
        this.message.set(id ? 'Task updated.' : 'Task created.');
        this.reset();
        this.load();
      },
      error: (err) => this.fail(err),
    });
  }

  remove(id: number): void {
    this.clear();
    this.http.delete(`/api/tasks/${id}`).subscribe({
      next: () => {
        this.message.set('Task deleted.');
        if (this.editingId() === id) this.reset();
        this.load();
      },
      error: (err) => this.fail(err),
    });
  }

  private clear(): void {
    this.message.set('');
    this.error.set('');
    this.deletingId.set(null);
  }

  private fail(err: HttpErrorResponse): void {
    this.error.set(errorText(err));
  }
}
