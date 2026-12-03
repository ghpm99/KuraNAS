import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivityEditDialog from './ActivityEditDialog';

const finishedActivity = {
    id: 5,
    name: 'Treino',
    description: 'Corrida',
    start_time: '2026-06-01T10:00:00Z',
    end_time: { HasValue: true, Value: '2026-06-01T11:00:00Z' },
    ended_at: '2026-06-01T11:00:00Z',
    duration: 3600,
};

describe('components/activityDiary/ActivityEditDialog (no backend)', () => {
    it('opens with the activity inside the real provider without crashing', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivityEditDialog activity={finishedActivity} onClose={() => undefined} />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ACTIVITY_EDIT_TITLE')).toBeInTheDocument();
        expect(screen.getByDisplayValue('Treino')).toBeInTheDocument();
    });
});
