import { screen } from '@testing-library/react';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import DaySelector from './DaySelector';

describe('DaySelector without mocks', () => {
    it('shows today with the next day disabled against an absent backend', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <DaySelector />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ACTIVITY_DIARY_TODAY')).toBeInTheDocument();
        expect(screen.getByLabelText('ACTIVITY_DIARY_NEXT_DAY')).toBeDisabled();
        expect(screen.getByLabelText('ACTIVITY_DIARY_PREVIOUS_DAY')).toBeEnabled();
        expect(screen.queryByText('ACTIVITY_DIARY_GO_TO_TODAY')).not.toBeInTheDocument();
    });
});
