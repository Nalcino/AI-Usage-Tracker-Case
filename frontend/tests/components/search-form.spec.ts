import { TestBed } from '@angular/core/testing';

import { SearchForm } from '../../src/app/components/search-form/search-form';
import { UsageQuery } from '../../src/app/models/usage.model';

describe('SearchForm', () => {
  /** Preenche o ID, envia o formulário e devolve o que foi emitido e a tela. */
  async function submit(developerId: string) {
    const fixture = TestBed.createComponent(SearchForm);
    const emitted: UsageQuery[] = [];
    fixture.componentInstance.search.subscribe((query) => emitted.push(query));
    await fixture.whenStable();

    const element = fixture.nativeElement as HTMLElement;
    const input = element.querySelector('input')!;
    input.value = developerId;
    input.dispatchEvent(new Event('input'));
    element.querySelector('form')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
    return { emitted, element };
  }

  it('emite o ID sem espaços nas pontas e o mês atual', async () => {
    const { emitted } = await submit('  dev-123 ');
    expect(emitted).toEqual([
      { developerId: 'dev-123', month: new Date().toISOString().slice(0, 7) },
    ]);
  });

  it('não emite e mostra o erro quando o ID só tem espaços', async () => {
    const { emitted, element } = await submit('   ');
    expect(emitted).toEqual([]);
    expect(element.textContent).toContain('Informe o ID da pessoa desenvolvedora.');
  });
});
