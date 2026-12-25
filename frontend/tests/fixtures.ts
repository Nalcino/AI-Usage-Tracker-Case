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
