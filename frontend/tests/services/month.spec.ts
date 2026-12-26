import { recentMonths } from '../../src/app/services/month';

describe('recentMonths', () => {
  it('começa no mês atual e atravessa a virada do ano', () => {
    const months = recentMonths(new Date('2027-01-31T12:00:00Z'), 3);
    expect(months).toEqual([
      { value: '2027-01', label: 'janeiro de 2027' },
      { value: '2026-12', label: 'dezembro de 2026' },
      { value: '2026-11', label: 'novembro de 2026' },
    ]);
  });
});
