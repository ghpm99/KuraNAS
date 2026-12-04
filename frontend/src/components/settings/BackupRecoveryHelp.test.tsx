import { render, screen } from '@testing-library/react';
import BackupRecoveryHelp from './BackupRecoveryHelp';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            variables ? `${key} ${JSON.stringify(variables)}` : key,
    }),
}));

describe('components/settings/BackupRecoveryHelp', () => {
    it('renders the steps with placeholders when no destination is configured', () => {
        render(<BackupRecoveryHelp />);

        expect(screen.getByText('SETTINGS_BACKUP_RECOVERY_TITLE')).toBeInTheDocument();
        expect(screen.getAllByRole('listitem')).toHaveLength(4);
        expect(screen.getByText(/SETTINGS_BACKUP_RECOVERY_STEP_OPEN/).textContent).toContain(
            'SETTINGS_BACKUP_RECOVERY_DESTINATION_PLACEHOLDER'
        );
        expect(screen.queryByText(/SETTINGS_BACKUP_RECOVERY_RETENTION/)).not.toBeInTheDocument();
        expect(screen.getByText('SETTINGS_BACKUP_RECOVERY_DESTINATION_NOTE')).toBeInTheDocument();
    });

    it('points to the configured destination folders and states the retention', () => {
        render(<BackupRecoveryHelp destinationPath="/mnt/backup" retentionDays={30} />);

        expect(screen.getByText(/SETTINGS_BACKUP_RECOVERY_STEP_OPEN/).textContent).toContain(
            '/mnt/backup'
        );
        expect(screen.getByText(/SETTINGS_BACKUP_RECOVERY_STEP_CURRENT/).textContent).toContain(
            '/mnt/backup/current/SETTINGS_BACKUP_RECOVERY_ROOT_PLACEHOLDER/'
        );
        const versionsStep = screen.getByText(/SETTINGS_BACKUP_RECOVERY_STEP_VERSIONS/);
        expect(versionsStep.textContent).toContain(
            '/mnt/backup/_versions/SETTINGS_BACKUP_RECOVERY_STAMP_PLACEHOLDER/SETTINGS_BACKUP_RECOVERY_ROOT_PLACEHOLDER/'
        );
        expect(versionsStep.textContent).toContain(
            'SETTINGS_BACKUP_RECOVERY_RETENTION {"days":"30"}'
        );
    });
});
