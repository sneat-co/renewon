import { Route } from '@angular/router';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { RenewOnSpaceMenuComponent } from './space-menu/renewon-space-menu.component';
import { renewonRoutes } from './renewon-routing';

export const renewonSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        path: '',
        component: RenewOnSpaceMenuComponent,
        outlet: 'menu',
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'renewals',
      },
      ...renewonRoutes,
    ],
  },
];
