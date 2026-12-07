import { useEffect, useMemo, useState } from "react";
import { useIdioma } from "../i18n/idioma";
import { Boton } from "../ui";
import { chatAPI, type RevisionChatDatos } from "./chatApi";
import styles from "./RevisionChat.module.css";

interface ArchivoDiff { nombre: string; lineas: { tipo: "mas" | "menos" | "resto"; texto: string }[] }

/** Separa el texto de `git diff` en archivos. Solo lee texto: nada se ejecuta ni se interpreta como HTML. */
export function partirDiff(diff: string): ArchivoDiff[] {
  const archivos: ArchivoDiff[] = [];
  for (const linea of diff.split("\n")) {
    if (linea.startsWith("diff --git ")) {
      const nombre = linea.split(" b/").pop() ?? linea;
      archivos.push({ nombre, lineas: [] });
      continue;
    }
    const actual = archivos[archivos.length - 1];
    if (!actual || linea.startsWith("index ") || linea.startsWith("--- ") || linea.startsWith("+++ ")) continue;
    actual.lineas.push({ tipo: linea.startsWith("+") ? "mas" : linea.startsWith("-") ? "menos" : "resto", texto: linea });
  }
  return archivos;
}

/** Lo que cambió en la carpeta de la sesión respecto del último commit. Solo lectura. */
export function RevisionChat({projectId, id, trabajando}: {projectId: string; id: string; trabajando: boolean}) {
  const { t } = useIdioma();
  const [datos, setDatos] = useState<RevisionChatDatos>();
  const [fallo, setFallo] = useState(false);
  const [version, setVersion] = useState(0);

  useEffect(() => {
    if (trabajando) return;
    const stop = new AbortController();
    chatAPI.revision(projectId, id, stop.signal)
      .then(valor => { setDatos(valor); setFallo(false); })
      .catch(() => { if (!stop.signal.aborted) setFallo(true); });
    return () => stop.abort();
  }, [projectId, id, trabajando, version]);

  const archivos = useMemo(() => partirDiff(datos?.diff ?? ""), [datos?.diff]);
  return <div className={styles.revision}>
    <Boton tamano="sm" onClick={() => setVersion(n => n + 1)}>{t("cambios.actualizar")}</Boton>
    {fallo && <p role="alert">{t("revision.error")}</p>}
    {datos && !datos.available && <p>{t("revision.noDisponible")}</p>}
    {datos?.available && archivos.length === 0 && <p>{t("cambios.limpio")}</p>}
    {archivos.map(a => <section key={a.nombre} aria-label={a.nombre}>
      <h4 className={styles.archivo}>{a.nombre}</h4>
      <pre className={styles.diff}>{a.lineas.map((l, i) => <span key={i} className={styles[l.tipo]}>{l.texto}{"\n"}</span>)}</pre>
    </section>)}
    {datos?.truncated && <p>{t("revision.recortado")}</p>}
    <p className={styles.nota}>{t("revision.nota")}</p>
  </div>;
}
