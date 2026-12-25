import { Component, OnInit, inject, input, output } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { UsageQuery } from '../../models/usage.model';
import { recentMonths } from '../../services/month';

const MONTHS_AVAILABLE = 24;

/** Formulário de consulta: developer_id e mês. */
@Component({
  selector: 'app-search-form',
  imports: [ReactiveFormsModule],
  templateUrl: './search-form.html',
  styleUrl: './search-form.css',
})
export class SearchForm implements OnInit {
  readonly initial = input<UsageQuery>();
  readonly loading = input(false);
  readonly search = output<UsageQuery>();

  protected readonly months = recentMonths(new Date(), MONTHS_AVAILABLE);
  protected readonly form = inject(NonNullableFormBuilder).group({
    // \S exige ao menos um caractere que não seja espaço.
    developerId: ['', [Validators.required, Validators.pattern(/\S/)]],
    month: [this.months[0].value],
  });

  /** Preenche o formulário com a consulta que veio na URL. */
  ngOnInit(): void {
    const query = this.initial();
    if (query) {
      this.form.setValue({ developerId: query.developerId, month: query.month });
    }
  }

  /** Avisa o componente pai da consulta, ou mostra o erro do campo. */
  protected submit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const { developerId, month } = this.form.getRawValue();
    this.search.emit({ developerId: developerId.trim(), month });
  }
}
