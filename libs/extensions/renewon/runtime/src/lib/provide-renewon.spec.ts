import { RENEWON_SERVICE } from '@sneat/extension-renewon-contract';
import { ListService } from './services';
import { provideRenewOn } from './provide-renewon';

describe('provideRenewOn', () => {
  it('provides ListService and binds it to RENEWON_SERVICE', () => {
    const providers = provideRenewOn();
    expect(providers).toContain(ListService);
    expect(providers).toContainEqual({
      provide: RENEWON_SERVICE,
      useExisting: ListService,
    });
  });
});
