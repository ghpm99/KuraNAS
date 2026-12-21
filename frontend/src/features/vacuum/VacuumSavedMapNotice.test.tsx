import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VacuumSavedMapNotice from './VacuumSavedMapNotice';

describe('VacuumSavedMapNotice', () => {
    it('mounts without a backend and without a date', () => {
        expect(() =>
            renderWithoutBackend(<VacuumSavedMapNotice readAt={undefined} cloudFailure="" />)
        ).not.toThrow();
    });

    it('shows why the cloud failed and the warning about a rebuilt map', () => {
        renderWithoutBackend(
            <VacuumSavedMapNotice readAt="2026-11-25T10:00:00Z" cloudFailure="subscription expired" />
        );

        expect(screen.getByRole('status')).toHaveTextContent('subscription expired');
        expect(screen.getByRole('status')).toHaveTextContent('VACUUM_MAP_SAVED_WARNING');
    });
});
