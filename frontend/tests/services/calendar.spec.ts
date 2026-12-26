import { costLevel, firstWeekday } from '../../src/app/services/calendar';

describe('calendário', () => {
  it('sabe em que dia da semana o mês começa', () => {
    expect(firstWeekday('2026-12')).toBe(2); // terça-feira
    expect(firstWeekday('2026-11')).toBe(0); // domingo
  });

  it('dá o tom mais forte ao dia de maior gasto e nenhum aos dias sem uso', () => {
    expect(costLevel(28, 28)).toBe(4);
    expect(costLevel(10, 28)).toBe(2);
    expect(costLevel(0.01, 28)).toBe(1);
    expect(costLevel(0, 28)).toBe(0);
    expect(costLevel(0, 0)).toBe(0);
  });
});
