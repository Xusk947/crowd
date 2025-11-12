const IS_DEBUG = process.env.NODE_ENV === 'development';

export const debug = {
    log: (...args: unknown[]) => {
        if (IS_DEBUG) {
            console.log(...args);
        }
    },
    error: (...args: unknown[]) => {
        console.error(...args);
    },
    warn: (...args: unknown[]) => {
        if (IS_DEBUG) {
            console.warn(...args);
        }
    }
};
