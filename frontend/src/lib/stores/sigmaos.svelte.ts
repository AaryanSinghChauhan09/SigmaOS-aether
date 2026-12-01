export interface SigmaOSCapabilities {
    available: boolean;
    version: string;
    themesDir: string;
    stateDir: string;
    currentTheme: string;
    overrideApps: string[];
}

const EMPTY_CAPABILITIES: SigmaOSCapabilities = {
    available: false,
    version: '',
    themesDir: '',
    stateDir: '',
    currentTheme: '',
    overrideApps: [],
};

let capabilities = $state<SigmaOSCapabilities>({...EMPTY_CAPABILITIES});
let initialized = false;
let initialization: Promise<void> | null = null;

export function getSigmaOSCapabilities(): SigmaOSCapabilities {
    return capabilities;
}

export function getSigmaOSAvailable(): boolean {
    return capabilities.available;
}

export async function refreshSigmaOSCapabilities(): Promise<void> {
    try {
        const {GetSigmaOSCapabilities} = await import(
            '../../../wailsjs/go/main/App'
        );
        capabilities = await GetSigmaOSCapabilities();
    } catch {
        capabilities = {...EMPTY_CAPABILITIES};
    }
    initialized = true;
}

export function initSigmaOSCapabilities(): Promise<void> {
    if (initialized) return Promise.resolve();
    if (!initialization) {
        initialization = refreshSigmaOSCapabilities().finally(() => {
            initialization = null;
        });
    }
    return initialization;
}
