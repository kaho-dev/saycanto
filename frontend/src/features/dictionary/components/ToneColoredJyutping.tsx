import { parseJyutping, TONE_CLASSES } from "../jyutpingTones";

/**
 * Renders Jyutping with each syllable coloured by its tone (the trailing
 * digit 1-6 stays visible inside the coloured span). The coloured spans are
 * hidden from screen readers and a visually hidden span carries the plain
 * text, so assistive tech reads the original Jyutping.
 */
export function ToneColoredJyutping({
  text,
  className,
}: {
  text: string;
  className?: string;
}) {
  const segments = parseJyutping(text);
  return (
    <span className={className}>
      <span aria-hidden="true">
        {segments.map((segment, index) =>
          segment.kind === "tone" ? (
            <span key={index} className={TONE_CLASSES[segment.tone]}>
              {segment.text}
            </span>
          ) : (
            <span key={index}>{segment.text}</span>
          )
        )}
      </span>
      <span className="sr-only">{text}</span>
    </span>
  );
}
