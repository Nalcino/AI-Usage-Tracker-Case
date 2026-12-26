/** Ferramentas de IA conhecidas pela API. */
export type Tool = 'devin' | 'copilot' | 'bedrock';

/**
 * Nome de exibição, unidade de "quantity" e cor de cada ferramenta. A cor é sempre
 * a mesma em todos os gráficos, e o trio foi conferido para daltonismo.
 */
export const TOOLS: Record<Tool, { label: string; unit: string; color: string }> = {
  devin: { label: 'Devin', unit: 'ACUs', color: '#1f5fbf' },
  copilot: { label: 'GitHub Copilot', unit: 'requisições', color: '#ec7000' },
  bedrock: { label: 'Amazon Bedrock', unit: 'tokens', color: '#0f9d8a' },
};

/** Ordem fixa das ferramentas nos gráficos. */
export const TOOL_ORDER: Tool[] = ['devin', 'copilot', 'bedrock'];

/** Consumo acumulado de uma ferramenta no mês. */
export interface ToolUsage {
  quantity: number;
  cost_usd: number;
  events: number;
}

/** Resposta de GET /developers/{id}/summary. */
export interface UsageSummary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Partial<Record<Tool, ToolUsage>>;
  last_activity: string | null;
}

/** Um evento da listagem. */
export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

/** Resposta de GET /developers/{id}/events. Sem next_token, é a última página. */
export interface EventPage {
  items: UsageEvent[];
  next_token?: string;
}

/** O que a pessoa preencheu no formulário de consulta. */
export interface UsageQuery {
  developerId: string;
  month: string;
}

/** Corpo das respostas de erro da API. */
export interface ApiErrorBody {
  errors: { field?: string; message: string }[];
}
