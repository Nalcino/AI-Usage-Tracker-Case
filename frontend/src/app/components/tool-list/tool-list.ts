import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';

import { TOOLS, Tool, UsageSummary } from '../../models/usage.model';

/** Ferramentas exibidas sem consumo, só com o motivo. Não existem na API. */
const UNAVAILABLE_TOOLS = [{ label: 'Claude', reason: 'Indisponível no momento' }];

/** Lista com o consumo do mês separado por ferramenta. */
@Component({
  selector: 'app-tool-list',
  imports: [CurrencyPipe, DecimalPipe],
  templateUrl: './tool-list.html',
  styleUrl: './tool-list.css',
})
export class ToolList {
  readonly byTool = input.required<UsageSummary['by_tool']>();
  /** Marca as ferramentas quando a cota da pessoa foi atingida. */
  readonly blocked = input(false);

  protected readonly unavailable = UNAVAILABLE_TOOLS;

  /** Transforma o objeto da API em linhas, da ferramenta mais cara para a mais barata. */
  protected readonly rows = computed(() =>
    Object.entries(this.byTool())
      .map(([tool, usage]) => ({ ...TOOLS[tool as Tool], ...usage }))
      .sort((a, b) => b.cost_usd - a.cost_usd),
  );
}
