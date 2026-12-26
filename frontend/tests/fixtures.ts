import { Dashboard, DeveloperUsage } from '../src/app/models/budget.model';
import { EventPage, UsageEvent, UsageSummary } from '../src/app/models/usage.model';

/** Cria um resumo de dezembro/2026, com as alterações pedidas pelo teste. */
export function makeSummary(changes: Partial<UsageSummary> = {}): UsageSummary {
  return {
    developer_id: 'dev-123',
    month: '2026-12',
    total_cost_usd: 1182.4,
    total_events: 42,
    by_tool: {
      copilot: { quantity: 830, cost_usd: 33.2, events: 30 },
      devin: { quantity: 40.5, cost_usd: 1149.2, events: 12 },
    },
    last_activity: '2026-12-15T10:30:00Z',
    ...changes,
  };
}

/** Cria um evento com o identificador informado. */
export function makeEvent(id: string): UsageEvent {
  return {
    event_id: id,
    tool: 'devin',
    quantity: 2,
    cost_usd: 4.5,
    timestamp: '2026-12-01T01:00:00Z',
  };
}

/** Cria uma página de eventos; com token, indica que há mais. */
export function makePage(ids: string[], next_token?: string): EventPage {
  return { items: ids.map(makeEvent), next_token };
}

/** Cria o dashboard de dezembro/2026, com um crédito e dois dias de uso. */
export function makeDashboard(): Dashboard {
  return {
    developer_id: 'dev-123',
    month: '2026-12',
    name: 'Ana Lima',
    budget: {
      monthly_limit_usd: 120,
      credits_usd: 50,
      total_usd: 170,
      spent_usd: 93.8,
      blocked: false,
    },
    credits: [
      {
        credit_id: 'c1',
        month: '2026-12',
        amount_usd: 50,
        reason: 'Migração de projeto',
        created_at: '2026-12-10T12:00:00Z',
      },
    ],
    daily: [
      { date: '2026-12-03', total_cost_usd: 30, by_tool: { devin: 20, copilot: 10 } },
      { date: '2026-12-31', total_cost_usd: 63.8, by_tool: { bedrock: 63.8 } },
    ],
  };
}

/** Cria uma pessoa da visão administrativa com o gasto informado. */
export function makeDeveloper(id: string, name: string, spent: number): DeveloperUsage {
  return {
    developer_id: id,
    name,
    budget: {
      monthly_limit_usd: 100,
      credits_usd: 0,
      total_usd: 100,
      spent_usd: spent,
      blocked: spent >= 100,
    },
    by_tool: { devin: { quantity: 1, cost_usd: spent, events: 1 } },
  };
}
