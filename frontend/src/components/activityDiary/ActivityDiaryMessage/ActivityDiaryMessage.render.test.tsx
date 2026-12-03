import { fireEvent, screen } from '@testing-library/react';
import ActivityDiaryForm from '@/components/activityDiary/ActivityDiaryForm';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryMessage from './ActivityDiaryMessage';

describe('ActivityDiaryMessage without mocks', () => {
    it('renders nothing until there is a message and then shows the validation text', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivityDiaryMessage />
                <ActivityDiaryForm />
            </ActivityDiaryProvider>
        );

        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
        fireEvent.change(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER'), {
            target: { value: '   ' },
        });
        fireEvent.submit(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER').closest('form')!);

        expect(await screen.findByText('ACTIVITY_NAME_EMPTY_ERROR')).toBeInTheDocument();
    });
});
