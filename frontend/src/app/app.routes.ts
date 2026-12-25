import { Routes } from '@angular/router';

import { AdminPage } from './pages/admin-page/admin-page';
import { UsagePage } from './pages/usage-page/usage-page';

/** Endereços da aplicação. */
export const routes: Routes = [
  { path: '', component: UsagePage },
  { path: 'admin', component: AdminPage },
  { path: '**', redirectTo: '' },
];
