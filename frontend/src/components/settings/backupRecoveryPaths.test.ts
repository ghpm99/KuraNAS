import { backupRecoveryPathsFor } from './backupRecoveryPaths';

describe('components/settings/backupRecoveryPaths', () => {
    it('builds the current and versions paths with the POSIX separator', () => {
        expect(backupRecoveryPathsFor('/mnt/backup', '<root>', '<stamp>')).toEqual({
            currentCopiesPath: '/mnt/backup/current/<root>/',
            versionsPath: '/mnt/backup/_versions/<stamp>/<root>/',
        });
    });

    it('keeps the Windows separator and drops trailing separators of the destination', () => {
        expect(backupRecoveryPathsFor('E:\\Backup\\', '<root>', '<stamp>')).toEqual({
            currentCopiesPath: 'E:\\Backup\\current\\<root>\\',
            versionsPath: 'E:\\Backup\\_versions\\<stamp>\\<root>\\',
        });
    });
});
