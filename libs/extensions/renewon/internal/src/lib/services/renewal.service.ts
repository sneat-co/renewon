import { Injectable, inject, Injector } from '@angular/core';
import { Firestore as AngularFirestore } from '@angular/fire/firestore';
import { SneatApiService } from '@sneat/api';
import { ModuleSpaceItemService } from '@sneat/space-services';
import { Observable } from 'rxjs';
import {
  ICreateRenewalRequest,
  IRenewalBrief,
  IRenewalDbo,
} from '@sneat/extension-renewon-contract';

// RenewalService persists renewals via the backend (Firestore rules deny client
// writes) and watches them via the shared Firestore reads. Renewals live at
// spaces/{spaceID}/ext/renewon/renewals/{id}. Mirrors ListService.
@Injectable()
export class RenewalService extends ModuleSpaceItemService<
  IRenewalBrief,
  IRenewalDbo
> {
  constructor() {
    const afs = inject(AngularFirestore);
    const sneatApiService = inject(SneatApiService);
    const injector = inject(Injector);
    super(injector, 'renewon', 'renewals', afs, sneatApiService);
  }

  // createRenewal POSTs to the api4renewon backend (admin SDK write). The
  // authenticated user must be a member of the space (enforced server-side).
  public createRenewal(
    spaceID: string,
    request: ICreateRenewalRequest,
  ): Observable<{ id: string; renewal: IRenewalDbo }> {
    return this.sneatApiService.post(
      `v0/api4renewon/spaces/${spaceID}/renewals`,
      request,
    );
  }

  public deleteRenewal(spaceID: string, id: string): Observable<void> {
    return this.sneatApiService.delete(
      `v0/api4renewon/spaces/${spaceID}/renewals/${id}`,
    );
  }

  // watchRenewals streams the space's renewals from Firestore (client read).
  // Return type is inferred (Observable<IIdAndBriefAndDbo<...>[]>).
  public watchRenewals(spaceID: string) {
    return this.watchModuleSpaceItems<IRenewalDbo>(spaceID);
  }
}
