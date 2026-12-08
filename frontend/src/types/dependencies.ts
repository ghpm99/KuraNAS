export type ExternalDependency = {
    name: string;
    installed: boolean;
    version: string;
    enables: string;
    unavailable_without: string;
};
