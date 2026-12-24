"use client";

import katex from "katex";

interface MathTextProps {
  text: string;
  pure?: boolean;
  className?: string;
}

export function MathText({ text, pure = false, className }: MathTextProps) {
  // Mode 1: Seluruh string adalah ekspresi matematika (misal: "3^{9}")
  if (pure) {
    const html = katex.renderToString(text, {
      throwOnError: false,
    });

    return (
      <span className={className} dangerouslySetInnerHTML={{ __html: html }} />
    );
  }

  // Mode 2: Teks campuran dengan rumus di dalam $...$ (misal: "Sederhanakan $3^{3} \cdot 3^{3}$.")
  const parts = text.split(/(\$.*?\$)/g);

  return (
    <span className={className}>
      {parts.map((part, index) => {
        if (part.startsWith("$") && part.endsWith("$") && part.length > 2) {
          const tex = part.slice(1, -1);
          const html = katex.renderToString(tex, {
            throwOnError: false,
          });

          return (
            <span key={index} dangerouslySetInnerHTML={{ __html: html }} />
          );
        }

        return <span key={index}>{part}</span>;
      })}
    </span>
  );
}
