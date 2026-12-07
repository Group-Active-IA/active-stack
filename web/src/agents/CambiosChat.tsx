import { useEffect, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import type { ClaveTexto } from "../i18n/es";
import { Boton } from "../ui";
import { chatAPI, type CambiosChatDatos } from "./chatApi";
import styles from "./CambiosChat.module.css";

/** Archivos que git ve distintos en la carpeta del chat. Solo lectura; se actualiza al terminar cada turno. */
export function CambiosChat({projectId, id, trabajando}: {projectId: string; id: string; trabajando: boolean}) {
  const { t } = useIdioma();
  const [datos, setDatos] = useState<CambiosChatDatos>();
  const [fallo, setFallo] = useState(false);
  const [version, setVersion] = useState(0);

  useEffect(() => {
    if (trabajando) return;
    const stop = new AbortController();
    chatAPI.cambios(projectId, id, stop.signal)
      .then(valor => { setDatos(valor); setFallo(false); })
      .catch(() => { if (!stop.signal.aborted) setFallo(true); });
    return () => stop.abort();
  }, [projectId, id, trabajando, version]);

  return <div className={styles.cambios}>
    <Boton tamano="sm" onClick={() => setVersion(n => n + 1)}>{t("cambios.actualizar")}</Boton>
    {fallo && <p role="alert">{t("cambios.error")}</p>}
    {datos && !datos.available && <p>{t("cambios.noGit")}</p>}
    {datos?.available && datos.changes.length === 0 && <p>{t("cambios.limpio")}</p>}
    {datos?.available && datos.changes.length > 0 && <ul className={styles.lista} aria-label={t("cambios.titulo")}>
      {datos.changes.map(c => <li key={c.path}>
        <span className={styles.estado}>{t(`cambios.${c.status}` as ClaveTexto)}</span>
        <span className={styles.ruta}>{c.path}</span>
      </li>)}
    </ul>}
    {datos?.truncated && <p>{t("cambios.recortado")}</p>}
  </div>;
}
