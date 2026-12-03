import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivityList from './ActivityList';

describe('components/activityDiary/ActivityList (no backend)', () => {
    it('renders inside the real provider without crashing when the backend is absent', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivityList />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ACTIVITY_DIARY_LOAD_ERROR')).toBeInTheDocument();
    });
});
