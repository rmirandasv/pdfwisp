import { useEffect, useState } from "react";

/**
 * Suscribe a una media query de CSS y devuelve si se cumple.
 *
 * Se usa para decidir si la interfaz entra en modo compacto: por debajo del
 * corte el sidebar se dibuja como cajón superpuesto en vez de ocupar una
 * columna fija.
 */
export function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(
    () => typeof window !== "undefined" && window.matchMedia(query).matches,
  );

  useEffect(() => {
    const media = window.matchMedia(query);
    const onChange = (event: MediaQueryListEvent) => setMatches(event.matches);

    setMatches(media.matches);
    media.addEventListener("change", onChange);
    return () => media.removeEventListener("change", onChange);
  }, [query]);

  return matches;
}
