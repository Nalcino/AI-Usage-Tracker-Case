import { CurrencyPipe } from '@angular/common';
import { Component, inject, input, output, signal } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Observable } from 'rxjs';

import { DeveloperUsage } from '../../models/budget.model';
import { AdminService } from '../../services/admin.service';
import { toErrorMessage } from '../../services/api-error';
import { monthLabel } from '../../services/month';
import { BudgetBar } from '../budget-bar/budget-bar';

/** Uma pessoa na visão administrativa, com as ações de limite e crédito. */
@Component({
  selector: 'app-developer-row',
  imports: [CurrencyPipe, ReactiveFormsModule, RouterLink, BudgetBar],
  templateUrl: './developer-row.html',
  styleUrl: './developer-row.css',
})
export class DeveloperRow {
  private readonly admin = inject(AdminService);
  private readonly builder = inject(NonNullableFormBuilder);

  readonly developer = input.required<DeveloperUsage>();
  readonly month = input.required<string>();
  /** Emite uma mensagem depois de salvar, para a página recarregar os dados. */
  readonly changed = output<string>();

  protected readonly panel = signal<'limit' | 'credit' | null>(null);
  protected readonly saving = signal(false);
  protected readonly error = signal('');
  protected readonly monthLabel = monthLabel;

  protected readonly limitForm = this.builder.group({
    amount: [0, [Validators.required, Validators.min(0)]],
  });
  protected readonly creditForm = this.builder.group({
    amount: [50, [Validators.required, Validators.min(0.01)]],
    reason: ['', Validators.maxLength(100)],
  });

  // Gerado ao abrir o formulário e mantido se for preciso tentar de novo:
  // a API recusa o mesmo credit_id, então o crédito nunca é lançado duas vezes.
  private creditId = '';

  /** Abre o formulário de limite já com o valor atual. */
  protected openLimit(): void {
    this.limitForm.setValue({ amount: this.developer().budget.monthly_limit_usd });
    this.open('limit');
  }

  /** Abre o formulário de crédito com um novo identificador. */
  protected openCredit(): void {
    this.creditId = crypto.randomUUID();
    this.creditForm.reset();
    this.open('credit');
  }

  /** Fecha o formulário aberto. */
  protected close(): void {
    this.panel.set(null);
  }

  /** Salva o novo limite mensal. */
  protected saveLimit(): void {
    if (this.limitForm.invalid) {
      this.error.set('Informe um limite maior ou igual a 0.');
      return;
    }
    this.save(
      this.admin.updateLimit(this.developer().developer_id, this.limitForm.getRawValue().amount),
      `Limite de ${this.developer().name} atualizado.`,
    );
  }

  /** Libera o crédito para o mês exibido. */
  protected saveCredit(): void {
    if (this.creditForm.invalid) {
      this.error.set('Informe um valor maior que 0 e um motivo de até 100 caracteres.');
      return;
    }
    const { amount, reason } = this.creditForm.getRawValue();
    this.save(
      this.admin.addCredit(this.developer().developer_id, {
        credit_id: this.creditId,
        month: this.month(),
        amount_usd: amount,
        reason: reason.trim(),
      }),
      `Crédito liberado para ${this.developer().name}.`,
    );
  }

  /** Mostra um dos formulários, sem erros anteriores. */
  private open(panel: 'limit' | 'credit'): void {
    this.error.set('');
    this.panel.set(panel);
  }

  /** Executa a gravação e trata o resultado, igual para limite e crédito. */
  private save(request: Observable<unknown>, message: string): void {
    this.saving.set(true);
    this.error.set('');
    request.subscribe({
      next: () => {
        this.saving.set(false);
        this.close();
        this.changed.emit(message);
      },
      error: (error: unknown) => {
        this.saving.set(false);
        this.error.set(toErrorMessage(error));
      },
    });
  }
}
