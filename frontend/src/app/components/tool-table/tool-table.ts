import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { TOOLS, Tool, UsageSummary } from '../../models/usage.model';

/** Tabela com o consumo do mês separado por ferramenta. */
@Component({
  selector: 'app-tool-table',
  imports: [CurrencyPipe, DecimalPipe],
  templateUrl: './tool-table.html',
})
export class ToolTable {
  readonly byTool = input.required<UsageSummary['by_tool']>();

  /** Transforma o objeto da API em linhas, da ferramenta mais cara para a mais barata. */
  protected readonly rows = computed(() =>
    Object.entries(this.byTool())
      .map(([tool, usage]) => ({ ...TOOLS[tool as Tool], ...usage }))
      .sort((a, b) => b.cost_usd - a.cost_usd),
  );
}
