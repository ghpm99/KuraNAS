import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ActivityDiaryPage from '.';

describe('ActivityDiaryPage without mocks', () => {
    it('mounts the whole diary against an absent backend with one heading and a usable form', async () => {
        renderWithoutBackend(<ActivityDiaryPage />);

        expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
        expect(screen.getByPlaceholderText('ACTIVITY_NAME_PLACEHOLDER')).toBeEnabled();
        expect(screen.getByRole('button', { name: 'ACTIVITY_DIARY_RELOAD' })).toBeInTheDocument();
        expect(await screen.findByText('ACTIVITY_NONE_RUNNING')).toBeInTheDocument();
        expect(await screen.findByText('ACTIVITY_DIARY_SUMMARY_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
