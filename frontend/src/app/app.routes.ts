import { Routes } from '@angular/router';

import { adminOnly, loggedIn } from './core/http-and-guards';
import { AccessPage } from './pages/access';
import { LoginPage } from './pages/login';
import { RegisterPage } from './pages/register';
import { TasksPage } from './pages/tasks';
import { UsersPage } from './pages/users';

export const routes: Routes = [
  { path: 'login', component: LoginPage },
  { path: 'register', component: RegisterPage },
  { path: 'tasks', component: TasksPage, canActivate: [loggedIn] },
  { path: 'users', component: UsersPage, canActivate: [loggedIn, adminOnly] },
  { path: 'access', component: AccessPage, canActivate: [loggedIn] },
  { path: '**', redirectTo: 'tasks' },
];
