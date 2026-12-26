import { Tool, UsageSummary } from './usage.model';

/** Orçamento do mês: limite + créditos, comparado com o gasto. */
export interface Budget {
  monthly_limit_usd: number;
  credits_usd: number;
  total_usd: number;
  spent_usd: number;
  blocked: boolean; // cota da pessoa atingida; sempre false no total do time
}

/** Valor extra liberado para uma pessoa em um mês. */
export interface Credit {
  credit_id: string;
  month: string;
  amount_usd: number;
  reason: string;
  created_at: string;
}

/** Custo de um dia, separado por ferramenta. */
export interface DailyUsage {
  date: string; // AAAA-MM-DD
  total_cost_usd: number;
  by_tool: Partial<Record<Tool, number>>;
}

/** Resposta de GET /developers/{id}/dashboard. */
export interface Dashboard {
  developer_id: string;
  month: string;
  name: string;
  budget: Budget | null; // null quando a pessoa não está cadastrada
  credits: Credit[];
  daily: DailyUsage[];
}

/** Uma pessoa na visão administrativa. */
export interface DeveloperUsage {
  developer_id: string;
  name: string;
  budget: Budget;
  by_tool: UsageSummary['by_tool'];
}

/** Resposta de GET /admin/developers. */
export interface TeamUsage {
  month: string;
  budget: Budget;
  items: DeveloperUsage[];
}

/** Corpo de POST /admin/developers. */
export interface NewDeveloper {
  developer_id: string;
  name: string;
  monthly_limit_usd: number;
}

/** Corpo de POST /admin/developers/{id}/credits. */
export interface NewCredit {
  credit_id: string;
  month: string;
  amount_usd: number;
  reason: string;
}
