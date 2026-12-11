import { useEffect, useState } from "react";
import { useIdioma } from "../../i18n/idioma";

export function ArtefactoTexto({nombre, texto, claseVista}: {nombre: string; texto: string; claseVista: string}) {
  const {t} = useIdioma();
  const [url, setUrl] = useState<string>();

  useEffect(() => {
    const objectURL = URL.createObjectURL(new Blob([texto], {type: "text/plain;charset=utf-8"}));
    setUrl(objectURL);
    return () => URL.revokeObjectURL(objectURL);
  }, [texto]);

  return <section aria-label={nombre}>
    <p>{nombre} {url && <a href={url} target="_blank" rel="noreferrer">{t("chat.artefactoAbrir", nombre)}</a>}</p>
    <pre className={claseVista}>{texto}</pre>
  </section>;
}
