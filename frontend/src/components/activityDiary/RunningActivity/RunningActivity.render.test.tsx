import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import RunningActivity from './RunningActivity';

describe('components/activityDiary/RunningActivity (no backend)', () => {
    it('renders the empty state inside the real provider when the backend is absent', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <RunningActivity />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ACTIVITY_NONE_RUNNING')).toBeInTheDocument();
    });
});
