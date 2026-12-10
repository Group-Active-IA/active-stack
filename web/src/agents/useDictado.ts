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

type ConstructorDictado = {
  new(): MotorDictado;
  available?: (opciones: {langs: string[]; processLocally: true}) => Promise<string>;
};

type Estado = "inactivo" | "comprobando" | "escuchando" | "terminando" |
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

  async function iniciar() {
    if (!habilitado || vigente.current || document.hidden) return;
    const intento: Intento = {texto: ""};
    vigente.current = intento;
    setEstado("comprobando");

    function fallar(causa: Estado) {
      if (vigente.current !== intento) return;
      vigente.current = undefined;
      apagar(intento.motor);
      setEstado(causa);
      destino.current.enfocar();
    }

    const Motor = constructorLocal();
    const lang = idioma === "es" ? "es-AR" : "en-US";
    try {
      if (!Motor?.available || await Motor.available({langs: [lang], processLocally: true}) !== "available") {
        fallar("noDisponible");
        return;
      }
    } catch {
      fallar("noDisponible");
      return;
    }
    if (vigente.current !== intento) return;

    try {
      const motor = new Motor();
      intento.motor = motor;
      if (!("processLocally" in motor)) {
        fallar("noDisponible");
        return;
      }
      motor.processLocally = true;
      if (!motor.processLocally) {
        fallar("noDisponible");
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
            fallar("limite");
            return;
          }
          fragmentos.push(texto);
        }
        intento.texto = fragmentos.join(" ");
      };
      motor.onerror = ({error}) => {
        switch (error) {
          case "not-allowed": fallar("permiso"); break;
          case "service-not-allowed":
          case "language-not-supported": fallar("noDisponible"); break;
          case "no-speech": fallar("sinVoz"); break;
          default: fallar("error");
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
      fallar(error instanceof DOMException && (error.name === "NotAllowedError" || error.name === "SecurityError")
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
      vigente.current = undefined;
      apagar(intento.motor);
      setEstado("error");
      destino.current.enfocar();
    }
  }

  const enCurso = estado === "comprobando" || estado === "escuchando" || estado === "terminando";
  return {estado, enCurso, iniciar, terminar, cancelar};
}
