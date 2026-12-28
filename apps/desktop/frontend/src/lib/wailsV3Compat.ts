import { Application, Browser, Call, Events, Window as WailsWindow } from '@wailsio/runtime';
import type { AppBridge, RuntimeBridge } from './wire';

// Wails v3 bindings address methods by the fully qualified name of the bound
// service method. Kurlo's existing frontend still calls the v2 style
// window.go.api.App.<Method> globals, so this module exposes a thin adapter
// over the v3 runtime instead of rewriting every call site.
const APP_METHOD_PREFIX = 'github.com/stormhop/kurlo/apps/desktop/internal/api.App.';

type DesktopWindow = Window & {
  webkit?: { messageHandlers?: { external?: { postMessage?: unknown } } };
  chrome?: { webview?: { postMessage?: unknown } };
  wails?: { invoke?: unknown };
};

export function isWailsDesktop(): boolean {
  if (typeof window === 'undefined') return false;
  const host = window as DesktopWindow;
  return Boolean(
    host.webkit?.messageHandlers?.external?.postMessage ||
    host.chrome?.webview?.postMessage ||
    host.wails?.invoke
  );
}

function createAppBridge(): AppBridge {
  const methods = new Map<string, (...args: unknown[]) => Promise<unknown>>();
  return new Proxy({} as AppBridge, {
    get(_target, property) {
      if (typeof property !== 'string' || property === 'then' || property === 'toJSON') return undefined;
      let method = methods.get(property);
      if (!method) {
        method = (...args: unknown[]) => Call.ByName(`${APP_METHOD_PREFIX}${property}`, ...args);
        methods.set(property, method);
      }
      return method;
    }
  });
}

function createRuntimeBridge(): RuntimeBridge {
  let offFileDrop: (() => void) | null = null;
  return {
    EventsOn<T>(eventName: string, callback: (payload: T) => void) {
      return Events.On(eventName, event => callback((event as { data: T }).data));
    },
    OnFileDrop(callback, _useDropTarget) {
      offFileDrop?.();
      offFileDrop = Events.On('wails:file-drop', event => {
        const payload = (event as { data?: { files?: string[]; x?: number; y?: number } }).data;
        if (!payload || !Array.isArray(payload.files)) return;
        callback(payload.x ?? 0, payload.y ?? 0, payload.files);
      });
    },
    OnFileDropOff() {
      offFileDrop?.();
      offFileDrop = null;
    },
    BrowserOpenURL(url) {
      void Browser.OpenURL(url);
    },
    WindowMinimise() {
      return WailsWindow.Minimise();
    },
    WindowToggleMaximise() {
      return WailsWindow.ToggleMaximise();
    },
    WindowIsMaximised() {
      return WailsWindow.IsMaximised();
    },
    WindowSetLightTheme() {},
    WindowSetDarkTheme() {},
    WindowSetBackgroundColour(r, g, b, a) {
      return WailsWindow.SetBackgroundColour(r, g, b, a);
    },
    Quit() {
      return Application.Quit();
    }
  };
}

export function installWailsV3Compat() {
  if (typeof window === 'undefined' || !isWailsDesktop()) return;
  window.runtime ??= createRuntimeBridge();
  window.go ??= {};
  window.go.api ??= {};
  window.go.api.App ??= createAppBridge();
}
