/** Marcas do eixo, da maior para zero, em passos "redondos" (1, 2, 2,5 ou 5 × 10ⁿ). */
export function axisTicks(max: number): number[] {
  if (max <= 0) {
    return [1, 0];
  }
  const rough = max / 4;
  const magnitude = 10 ** Math.floor(Math.log10(rough));
  const step = [1, 2, 2.5, 5, 10].map((n) => n * magnitude).find((n) => n >= rough)!;
  const count = Math.ceil(max / step);
  return Array.from({ length: count + 1 }, (_, i) => (count - i) * step);
}
