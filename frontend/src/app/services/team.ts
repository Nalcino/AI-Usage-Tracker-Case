import { DeveloperUsage } from '../models/budget.model';
import { TOOL_ORDER, UsageSummary } from '../models/usage.model';

/** Soma o consumo de todas as pessoas por ferramenta. */
export function teamByTool(developers: DeveloperUsage[]): UsageSummary['by_tool'] {
  const total: UsageSummary['by_tool'] = {};
  for (const { by_tool } of developers) {
    for (const tool of TOOL_ORDER) {
      const usage = by_tool[tool];
      if (usage) {
        const sum = total[tool] ?? { quantity: 0, cost_usd: 0, events: 0 };
        total[tool] = {
          quantity: sum.quantity + usage.quantity,
          cost_usd: sum.cost_usd + usage.cost_usd,
          events: sum.events + usage.events,
        };
      }
    }
  }
  return total;
}
