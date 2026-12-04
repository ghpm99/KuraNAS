const windowsSeparator = '\\';
const posixSeparator = '/';

export const BACKUP_CURRENT_DIR_NAME = 'current';
export const BACKUP_VERSIONS_DIR_NAME = '_versions';

const pathSeparatorFor = (destinationPath: string): string =>
    destinationPath.includes(windowsSeparator) ? windowsSeparator : posixSeparator;

const withoutTrailingSeparators = (destinationPath: string): string =>
    destinationPath.replace(/[\\/]+$/, '');

export type BackupRecoveryPaths = {
    currentCopiesPath: string;
    versionsPath: string;
};

export const backupRecoveryPathsFor = (
    destinationPath: string,
    rootNamePlaceholder: string,
    versionStampPlaceholder: string
): BackupRecoveryPaths => {
    const separator = pathSeparatorFor(destinationPath);
    const destinationBase = withoutTrailingSeparators(destinationPath);
    const joinSegments = (...segments: string[]) =>
        [destinationBase, ...segments].join(separator) + separator;
    return {
        currentCopiesPath: joinSegments(BACKUP_CURRENT_DIR_NAME, rootNamePlaceholder),
        versionsPath: joinSegments(
            BACKUP_VERSIONS_DIR_NAME,
            versionStampPlaceholder,
            rootNamePlaceholder
        ),
    };
};
