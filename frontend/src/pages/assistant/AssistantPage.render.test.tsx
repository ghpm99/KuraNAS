import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AssistantPage from '.';

describe('AssistantPage without mocks', () => {
    it('mounts the whole assistant against an absent backend with a usable message field', async () => {
        renderWithoutBackend(<AssistantPage />);

        expect(screen.getByText('ASSISTANT_TITLE')).toBeInTheDocument();
        expect(screen.getByLabelText('ASSISTANT_PLACEHOLDER')).toBeEnabled();
        expect(screen.getByRole('button', { name: 'ASSISTANT_NEW_CONVERSATION' })).toBeInTheDocument();
        expect(await screen.findByText('ASSISTANT_CONVERSATIONS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
