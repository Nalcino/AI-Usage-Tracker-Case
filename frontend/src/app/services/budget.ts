import { Budget } from '../models/budget.model';

/** Situação do orçamento, com texto e símbolo para não depender só da cor. */
export interface BudgetStatus {
  level: 'ok' | 'warning' | 'exceeded';
  label: string;
}

const WARNING_PERCENT = 80;

/** Percentual usado do orçamento. Gasto sem orçamento conta como 100%. */
export function usedPercent({ spent_usd, total_usd }: Budget): number {
  if (total_usd <= 0) {
    return spent_usd > 0 ? 100 : 0;
  }
  return (spent_usd / total_usd) * 100;
}

/** Classifica o orçamento. Quem decide o bloqueio é a API; aqui só escolhemos o texto. */
export function budgetStatus(budget: Budget): BudgetStatus {
  if (budget.blocked) {
    return { level: 'exceeded', label: '✕ Bloqueado' };
  }
  const percent = usedPercent(budget);
  if (percent >= 100) {
    return { level: 'exceeded', label: '✕ Limite atingido' };
  }
  if (percent >= WARNING_PERCENT) {
    return { level: 'warning', label: '! Perto do limite' };
  }
  return { level: 'ok', label: '✓ Dentro do limite' };
}

/** Quantidade de dias de um mês AAAA-MM. */
export function daysInMonth(month: string): number {
  const [year, number] = month.split('-').map(Number);
  // O "dia 0" do mês seguinte é o último dia deste.
  return new Date(Date.UTC(year, number, 0)).getUTCDate();
}

/** Projeção e renovação do mês corrente, ou null para os demais meses. */
export function forecast(month: string, spent: number, now: Date) {
  if (now.toISOString().slice(0, 7) !== month) {
    return null;
  }
  const today = now.getUTCDate();
  const days = daysInMonth(month);
  return {
    // Supõe que o ritmo médio até hoje continue até o fim do mês.
    projectedUsd: (spent / today) * days,
    daysToRenewal: days - today + 1,
  };
}
