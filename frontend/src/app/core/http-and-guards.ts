import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';

import { Auth } from './auth';

/** Adds the token to API calls and signs the user out when the server rejects it. */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(Auth);
  const token = auth.token;
  if (!token || !req.url.startsWith('/api/') || req.url === '/api/auth/login') {
    return next(req);
  }
  return next(req.clone({ setHeaders: { Authorization: `Bearer ${token}` } })).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status === 401) auth.logout('Your session has expired. Please log in again.');
      return throwError(() => err);
    }),
  );
};

// Guards only control which screens are shown. The backend enforces the real rules.
export const loggedIn: CanActivateFn = () =>
  inject(Auth).user() ? true : inject(Router).createUrlTree(['/login']);

export const adminOnly: CanActivateFn = () =>
  inject(Auth).isAdmin() ? true : inject(Router).createUrlTree(['/tasks']);
