import { Component, type ReactNode } from "react";

// Si una tarjeta no se puede dibujar, solo ella cae: el resto del chat sigue.
export class TarjetaSegura extends Component<{ aviso: string; children: ReactNode }, { fallo: boolean }> {
  state = { fallo: false };
  static getDerivedStateFromError() { return { fallo: true }; }
  render() {
    return this.state.fallo ? <p role="status">{this.props.aviso}</p> : this.props.children;
  }
}
