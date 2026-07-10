import { NgModule } from '@angular/core';
import {
  IRenewOnAppStateService,
  RenewOnAppStateService,
} from './renewon-app-state.service';

// Provides the template UI-state service. The concrete ListService is no longer
// provided here — it is bound to the RENEWON_SERVICE contract token by
// provideRenewOnInternal() at app bootstrap (the app is the composition root).
@NgModule({
  providers: [
    {
      provide: IRenewOnAppStateService,
      useClass: RenewOnAppStateService,
    },
  ],
})
export class RenewOnCoreServicesModule {}
