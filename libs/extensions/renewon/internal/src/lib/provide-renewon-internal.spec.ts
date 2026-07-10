import { RENEWON_SERVICE } from '@sneat/extension-renewon-contract';
import { ListService } from './services';
import { provideRenewOnInternal } from './provide-renewon-internal';

describe('provideRenewOnInternal', () => {
  it('provides ListService and binds it to RENEWON_SERVICE', () => {
    const providers = provideRenewOnInternal();
    expect(providers).toContain(ListService);
    expect(providers).toContainEqual({
      provide: RENEWON_SERVICE,
      useExisting: ListService,
    });
  });
});
