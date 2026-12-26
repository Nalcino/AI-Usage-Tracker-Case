/** Quantidade de tons do calendário, do gasto mais baixo ao mais alto. */
export const LEVELS = 4;

/** Dia da semana em que o mês AAAA-MM começa: 0 é domingo. */
export function firstWeekday(month: string): number {
  return new Date(`${month}-01T00:00:00Z`).getUTCDay();
}

/** Tom de um dia, comparado ao dia de maior gasto. Zero é um dia sem uso. */
export function costLevel(cost: number, max: number): number {
  return cost > 0 ? Math.ceil((cost / max) * LEVELS) : 0;
}
