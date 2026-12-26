/** Conteúdo da caixa de dicas. */
export interface Tips {
  promotion: string;
  advice: string;
}

/**
 * Textos ilustrativos por mês. As promoções são fictícias; em um sistema real,
 * viriam de um cadastro mantido pelo time de governança.
 */
const TIPS_BY_MONTH: Record<string, Tips> = {
  '2026-07': {
    promotion: 'De 15/07 a 31/07, o modelo Sonnet 4.5, da Anthropic, está em promoção.',
    advice: 'Comece pelo modelo menor e só troque para um maior se o resultado não for suficiente.',
  },
  '2026-08': {
    promotion: 'De 10/08 a 25/08, o modelo GPT-Sol, da OpenAI, está em promoção.',
    advice: 'Envie só os arquivos relevantes: contexto menor custa menos e melhora a resposta.',
  },
  '2026-09': {
    promotion: 'De 01/09 a 15/09, o modelo Opus 5.5, da Anthropic, está em promoção.',
    advice: 'Peça um plano antes do código. Corrigir o plano é mais barato que refazer a entrega.',
  },
  '2026-10': {
    promotion: 'De 12/10 a 31/10, os modelos Sonnet 4.5 e GPT-Sol estão em promoção.',
    advice: 'Abra uma conversa nova ao mudar de assunto: o histórico longo também é cobrado.',
  },
  '2026-11': {
    promotion: 'De 20/11 a 30/11, os modelos Opus 5.5 e Sonnet 4.5 estão em promoção.',
    advice: 'Divida tarefas grandes em etapas e revise cada uma antes de seguir.',
  },
  '2026-12': {
    promotion:
      'De 15/12 a 31/12, os modelos Opus 5.5 e Sonnet 4.5, da Anthropic, e GPT-Sol, da OpenAI, estão em promoção. Se ainda não usou, vale conferir!',
    advice: 'Use modelos menores no dia a dia e guarde os maiores para problemas complexos.',
  },
};

/** Devolve as dicas do mês, ou null se não houver. */
export function tipsFor(month: string): Tips | null {
  return TIPS_BY_MONTH[month] ?? null;
}
