import { fireEvent, screen } from '@testing-library/react';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryReloadButton from './ActivityDiaryReloadButton';

describe('ActivityDiaryReloadButton without mocks', () => {
    it('mounts and can be clicked against an absent backend', () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivityDiaryReloadButton />
            </ActivityDiaryProvider>
        );

        const reloadButton = screen.getByRole('button', { name: 'ACTIVITY_DIARY_RELOAD' });
        fireEvent.click(reloadButton);

        expect(reloadButton).toBeEnabled();
    });
});
