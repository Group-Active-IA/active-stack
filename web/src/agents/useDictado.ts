import { useLayoutEffect, useRef, useState } from "react";

type ResultadoVoz = { isFinal: boolean; 0?: { transcript: string } };
type ResultadosVoz = { length: number; [indice: number]: ResultadoVoz };

interface MotorDictado {
  processLocally: boolean;
  lang: string;
  continuous: boolean;
  interimResults: boolean;
  onresult: ((evento: {results: ResultadosVoz}) => void) | null;
  onerror: ((evento: {error: string}) => void) | null;
  onend: (() => void) | null;
  start(): void;
  stop(): void;
  abort(): void;
}

type OpcionesLocales = {langs: string[]; processLocally: true};

type ConstructorDictado = {
  new(): MotorDictado;
  available?: (opciones: OpcionesLocales) => Promise<string>;
  install?: (opciones: OpcionesLocales) => Promise<boolean>;
};

type Estado = "inactivo" | "comprobando" | "escuchando" | "terminando" |
  "ofrecerPaquete" | "preparandoPaquete" | "paqueteListo" | "errorPaquete" |
  "noDisponible" | "permiso" | "sinVoz" | "error" | "limite";
type Intento = {motor?: MotorDictado; texto: string};
const MAX_TEXTO = 64 << 10;

function constructorLocal() {
  const navegador = window as Window & {
    SpeechRecognition?: ConstructorDictado;
    webkitSpeechRecognition?: ConstructorDictado;
  };
  if (navegador.SpeechRecognition?.available) return navegador.SpeechRecognition;
  return navegador.webkitSpeechRecognition;
}

function desconectar(motor: MotorDictado) {
  motor.onresult = null;
  motor.onerror = null;
  motor.onend = null;
}

function apagar(motor?: MotorDictado) {
  if (!motor) return;
  desconectar(motor);
  try { motor.abort(); } catch { /* El navegador ya puede haber detenido el micrófono. */ }
}

export function useDictado({habilitado, sesionId, idioma, alCompletar, enfocar}: {
  habilitado: boolean;
  sesionId: string;
  idioma: "es" | "en";
  alCompletar: (texto: string) => boolean;
  enfocar: () => void;
}) {
  const [estado, setEstado] = useState<Estado>("inactivo");
  const vigente = useRef<Intento | undefined>(undefined);
  const destino = useRef({alCompletar, enfocar});
  const lang = idioma === "es" ? "es-AR" : "en-US";

  useLayoutEffect(() => {
    destino.current = {alCompletar, enfocar};
  }, [alCompletar, enfocar]);

  useLayoutEffect(() => {
    setEstado("inactivo");
    function alOcultar() {
      if (!document.hidden || !vigente.current) return;
      const intento = vigente.current;
      vigente.current = undefined;
      apagar(intento.motor);
      setEstado("inactivo");
    }
    document.addEventListener("visibilitychange", alOcultar);
    return () => {
      document.removeEventListener("visibilitychange", alOcultar);
      const intento = vigente.current;
      vigente.current = undefined;
      apagar(intento?.motor);
    };
  }, [sesionId, idioma, habilitado]);

  function cancelar() {
    const intento = vigente.current;
    vigente.current = undefined;
    apagar(intento?.motor);
    setEstado("inactivo");
    destino.current.enfocar();
  }

  function cerrarConError(intento: Intento, causa: Estado) {
    if (vigente.current !== intento) return;
    vigente.current = undefined;
    apagar(intento.motor);
    const conservado = !intento.texto || destino.current.alCompletar(intento.texto);
    setEstado(conservado ? causa : "limite");
    destino.current.enfocar();
  }

  const ofrecerPaquete = estado === "ofrecerPaquete" || estado === "errorPaquete";

  async function prepararPaquete() {
    if (!habilitado || !ofrecerPaquete || vigente.current || document.hidden) return;
    const Motor = constructorLocal();
    if (!Motor?.install) return;
    const intento: Intento = {texto: ""};
    vigente.current = intento;
    setEstado("preparandoPaquete");
    let listo = false;
    try {
      // La llamada se hace directamente desde el clic de consentimiento.
      listo = await Motor.install({langs: [lang], processLocally: true});
    } catch { /* El navegador puede bloquear o rechazar la descarga. */ }
    if (vigente.current !== intento) return;
    vigente.current = undefined;
    setEstado(listo ? "paqueteListo" : "errorPaquete");
  }

  async function iniciar() {
    if (!habilitado || vigente.current || document.hidden) return;
    const intento: Intento = {texto: ""};
    vigente.current = intento;
    setEstado("comprobando");

    const Motor = constructorLocal();
    if (!Motor?.available) {
      cerrarConError(intento, "noDisponible");
      return;
    }
    let disponibilidad: string;
    try {
      disponibilidad = await Motor.available({langs: [lang], processLocally: true});
    } catch {
      cerrarConError(intento, "noDisponible");
      return;
    }
    if (vigente.current !== intento) return;
    if (disponibilidad !== "available") {
      const instalable = Motor.install && (disponibilidad === "downloadable" || disponibilidad === "downloading");
      if (instalable) {
        vigente.current = undefined;
        setEstado("ofrecerPaquete");
      } else {
        cerrarConError(intento, "noDisponible");
      }
      return;
    }

    try {
      const motor = new Motor();
      intento.motor = motor;
      if (!("processLocally" in motor)) {
        cerrarConError(intento, "noDisponible");
        return;
      }
      motor.processLocally = true;
      if (!motor.processLocally) {
        cerrarConError(intento, "noDisponible");
        return;
      }
      motor.lang = lang;
      motor.continuous = true;
      motor.interimResults = false;
      motor.onresult = ({results}) => {
        if (vigente.current !== intento) return;
        const fragmentos: string[] = [];
        let longitud = 0;
        for (let n = 0; n < results.length; n++) {
          const resultado = results[n];
          const texto = resultado?.isFinal ? resultado[0]?.transcript?.trim() : "";
          if (!texto) continue;
          longitud += texto.length + 1;
          if (longitud - 1 > MAX_TEXTO) {
            cerrarConError(intento, "limite");
            return;
          }
          fragmentos.push(texto);
        }
        intento.texto = fragmentos.join(" ");
      };
      motor.onerror = ({error}) => {
        switch (error) {
          case "not-allowed": cerrarConError(intento, "permiso"); break;
          case "service-not-allowed":
          case "language-not-supported": cerrarConError(intento, "noDisponible"); break;
          case "no-speech": cerrarConError(intento, "sinVoz"); break;
          default: cerrarConError(intento, "error");
        }
      };
      motor.onend = () => {
        if (vigente.current !== intento) return;
        vigente.current = undefined;
        desconectar(motor);
        if (!intento.texto) {
          setEstado("sinVoz");
        } else {
          setEstado(destino.current.alCompletar(intento.texto) ? "inactivo" : "limite");
        }
        destino.current.enfocar();
      };
      setEstado("escuchando");
      motor.start();
    } catch (error) {
      cerrarConError(intento, error instanceof DOMException && (error.name === "NotAllowedError" || error.name === "SecurityError")
        ? "permiso" : "error");
    }
  }

  function terminar() {
    const intento = vigente.current;
    if (estado !== "escuchando" || !intento?.motor) return;
    setEstado("terminando");
    try {
      intento.motor.stop();
    } catch {
      cerrarConError(intento, "error");
    }
  }

  const enCurso = estado === "comprobando" || estado === "escuchando" || estado === "terminando";
  return {estado, enCurso, ofrecerPaquete, prepararPaquete, iniciar, terminar, cancelar};
}
