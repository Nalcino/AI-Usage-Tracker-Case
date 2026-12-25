import { Component, computed, input } from '@angular/core';

import { tipsFor } from '../../services/tips';

/** Informativo com promoções e dicas de consumo inteligente do mês. */
@Component({
  selector: 'app-tips-box',
  templateUrl: './tips-box.html',
  styleUrl: './tips-box.css',
})
export class TipsBox {
  readonly month = input.required<string>();

  protected readonly tips = computed(() => tipsFor(this.month()));
}
