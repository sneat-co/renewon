import { renewonRoutes } from './renewon-routing';

describe('renewonRoutes', () => {
  it('exposes the lists overview route', () => {
    expect(renewonRoutes.some((r) => r.path === 'lists')).toBe(true);
  });

  it('exposes the list detail route with listType + listID params', () => {
    expect(
      renewonRoutes.some((r) => r.path === 'list/:listType/:listID'),
    ).toBe(true);
  });

  it('lazy-loads every route via loadComponent', () => {
    for (const route of renewonRoutes) {
      expect(typeof route.loadComponent).toBe('function');
    }
  });
});
