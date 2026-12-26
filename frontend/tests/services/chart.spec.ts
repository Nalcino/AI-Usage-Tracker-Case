import { axisTicks } from '../../src/app/services/chart';

describe('axisTicks', () => {
  it('usa passos redondos e cobre o maior valor', () => {
    expect(axisTicks(28.13)).toEqual([30, 20, 10, 0]);
    expect(axisTicks(100)).toEqual([100, 75, 50, 25, 0]);
  });

  it('funciona sem consumo', () => {
    expect(axisTicks(0)).toEqual([1, 0]);
  });
});
