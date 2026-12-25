/** Opção do seletor de mês. */
export interface MonthOption {
  value: string; // AAAA-MM, como a API espera
  label: string; // ex.: "dezembro de 2026"
}

/** Escreve um mês AAAA-MM por extenso. */
export function monthLabel(month: string): string {
  return new Date(`${month}-01T00:00:00Z`).toLocaleDateString('pt-BR', {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  });
}

/** Lista os últimos meses, começando pelo atual. Usa UTC, como a API. */
export function recentMonths(now: Date, count: number): MonthOption[] {
  return Array.from({ length: count }, (_, i) => {
    const date = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() - i, 1));
    const value = date.toISOString().slice(0, 7);
    return { value, label: monthLabel(value) };
  });
}
