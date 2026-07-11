import {
  ChangeDetectionStrategy,
  Component,
  inject,
  signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBadge,
  IonButton,
  IonButtons,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonItemDivider,
  IonItemGroup,
  IonLabel,
  IonList,
  IonMenuButton,
  IonNote,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import {
  SpaceBaseComponent,
  SpaceComponentBaseParams,
} from '@sneat/space-components';
import { ClassName } from '@sneat/ui';
import { Subscription } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import {
  groupRenewals,
  ICreateRenewalRequest,
  IRenewalDbo,
  IRenewalGroup,
  IRenewalWithID,
} from '@sneat/extension-renewon-contract';
import { RenewalService } from '@sneat/extension-renewon-internal';

// The RenewOn renewal dashboard: watches the space's renewals from Firestore,
// groups them (overdue / at-risk / upcoming), and lets a member add one via the
// backend. The space's default landing page.
@Component({
  selector: 'renewon-renewals-dashboard-page',
  templateUrl: './renewals-dashboard-page.component.html',
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonMenuButton,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
    IonItemGroup,
    IonItemDivider,
    IonInput,
    IonButton,
    IonNote,
    IonBadge,
  ],
  providers: [
    { provide: ClassName, useValue: 'RenewalsDashboardPageComponent' },
    SpaceComponentBaseParams,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RenewalsDashboardPageComponent extends SpaceBaseComponent {
  private readonly renewalService = inject(RenewalService);

  protected readonly $groups = signal<IRenewalGroup[] | undefined>(undefined);
  protected readonly $newTitle = signal('');
  protected readonly $newDate = signal('');
  protected readonly $adding = signal(false);

  private watchSub?: Subscription;

  protected override onSpaceDboChanged(): void {
    super.onSpaceDboChanged();
    this.watchRenewals();
  }

  private watchRenewals(): void {
    const spaceID = this.space?.id;
    if (!spaceID) {
      return;
    }
    this.watchSub?.unsubscribe();
    this.watchSub = this.renewalService
      .watchRenewals(spaceID)
      .pipe(takeUntil(this.destroyed$))
      .subscribe({
        next: (items) => {
          const renewals: IRenewalWithID[] = items
            .filter((i) => !!i.dbo)
            .map((i) => ({ id: i.id, dbo: i.dbo as IRenewalDbo }));
          const today = new Date().toISOString().slice(0, 10);
          this.$groups.set(groupRenewals(renewals, today));
        },
        error: (err) =>
          this.errorLogger.logError(err, 'Failed to watch renewals'),
      });
  }

  protected addRenewal(): void {
    const spaceID = this.space?.id;
    const title = this.$newTitle().trim();
    const renewalDate = this.$newDate();
    if (!spaceID || !title || !renewalDate) {
      return;
    }
    const request: ICreateRenewalRequest = { title, renewalDate };
    this.$adding.set(true);
    this.renewalService.createRenewal(spaceID, request).subscribe({
      next: () => {
        this.$newTitle.set('');
        this.$newDate.set('');
        this.$adding.set(false);
      },
      error: (err) => {
        this.$adding.set(false);
        this.errorLogger.logError(err, 'Failed to add renewal');
      },
    });
  }
}
