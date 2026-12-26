import { Component, inject, output, signal } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { AdminService } from '../../services/admin.service';
import { toErrorMessage } from '../../services/api-error';

/** Formulário para cadastrar uma pessoa com seu limite mensal. */
@Component({
  selector: 'app-developer-form',
  imports: [ReactiveFormsModule],
  templateUrl: './developer-form.html',
})
export class DeveloperForm {
  private readonly admin = inject(AdminService);

  /** Emite o nome de quem foi cadastrado. */
  readonly created = output<string>();

  protected readonly saving = signal(false);
  protected readonly error = signal('');
  protected readonly form = inject(NonNullableFormBuilder).group({
    developer_id: ['', [Validators.required, Validators.pattern(/\S/)]],
    name: ['', [Validators.required, Validators.pattern(/\S/), Validators.maxLength(100)]],
    monthly_limit_usd: [100, [Validators.required, Validators.min(0)]],
  });

  /** Envia o cadastro; as regras finais são sempre as da API. */
  protected submit(): void {
    if (this.form.invalid) {
      this.error.set('Preencha ID, nome e um limite maior ou igual a 0.');
      return;
    }
    this.saving.set(true);
    this.error.set('');

    const developer = this.form.getRawValue();
    this.admin.createDeveloper(developer).subscribe({
      next: () => {
        this.saving.set(false);
        this.form.reset();
        this.created.emit(developer.name.trim());
      },
      error: (error: unknown) => {
        this.saving.set(false);
        this.error.set(toErrorMessage(error));
      },
    });
  }
}
