import { screen } from '@testing-library/react';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryForm from './ActivityDiaryForm';

describe('ActivityDiaryForm without mocks', () => {
    it('mounts with the name suggestions against an absent backend', async () => {
        renderWithoutBackend(
            <ActivityDiaryProvider>
                <ActivityDiaryForm />
            </ActivityDiaryProvider>
        );

        expect(await screen.findByText('ADD_ACTIVITY')).toBeInTheDocument();
        expect(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER')).toHaveValue('');
    });
});
