import { screen, within } from '@testing-library/react';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivitySummary from './ActivitySummary';

describe('ActivitySummary without mocks', () => {
    it('shows the summary error instead of crashing when the backend is absent', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivitySummary />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ACTIVITY_DIARY_SUMMARY_LOAD_ERROR')).toBeInTheDocument();
        expect(within(screen.getByRole('alert')).getByRole('button')).toBeEnabled();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
