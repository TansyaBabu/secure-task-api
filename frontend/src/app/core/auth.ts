import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, map, tap } from 'rxjs';

export interface User {
  id: number;
  name: string;
  email: string;
  role: 'admin' | 'user';
  created_at: string;
}

interface Session {
  token: string;
  user: User;
}

// sessionStorage is per browser tab, so two tabs can be logged in as two different users.
const KEY = 'session';

function loadSession(): Session | null {
  try {
    return JSON.parse(sessionStorage.getItem(KEY) ?? 'null');
  } catch {
    return null;
  }
}

@Injectable({ providedIn: 'root' })
export class Auth {
  private http = inject(HttpClient);
  private router = inject(Router);
  private session = signal<Session | null>(loadSession());

  readonly user = computed(() => this.session()?.user ?? null);
  readonly isAdmin = computed(() => this.user()?.role === 'admin');
  readonly notice = signal('');

  get token(): string | null {
    return this.session()?.token ?? null;
  }

  register(name: string, email: string, password: string): Observable<unknown> {
    return this.http.post('/api/auth/register', { name, email, password });
  }

  login(email: string, password: string): Observable<void> {
    return this.http.post<{ data: Session }>('/api/auth/login', { email, password }).pipe(
      tap(({ data }) => this.save({ token: data.token, user: data.user })),
      map(() => undefined),
    );
  }

  /** Reloads the user from the server, so a changed role shows up. */
  refresh(): void {
    const token = this.token;
    if (!token) return;
    this.http.get<{ data: User }>('/api/auth/me').subscribe({
      next: ({ data }) => this.save({ token, user: data }),
      error: () => {}, // a 401 is handled by the interceptor
    });
  }

  logout(message = ''): void {
    this.session.set(null);
    sessionStorage.removeItem(KEY);
    this.notice.set(message);
    this.router.navigate(['/login']);
  }

  private save(session: Session): void {
    this.session.set(session);
    sessionStorage.setItem(KEY, JSON.stringify(session));
  }
}

export function errorText(err: HttpErrorResponse): string {
  const message = err.error?.error?.message;
  return message
    ? `${err.status}: ${message}`
    : 'Cannot reach the API. Check that the Go server is running on port 8080.';
}
