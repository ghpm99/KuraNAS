import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ChatScreen from './ChatScreen';

describe('ChatScreen without mocks', () => {
    it('mounts against an absent backend with title, message field and new conversation button', async () => {
        renderWithoutBackend(<ChatScreen />);

        expect(screen.getByText('ASSISTANT_TITLE')).toBeInTheDocument();
        expect(screen.getByLabelText('ASSISTANT_PLACEHOLDER')).toBeEnabled();
        expect(screen.getByRole('button', { name: 'ASSISTANT_NEW_CONVERSATION' })).toBeInTheDocument();
        expect(screen.getByText('ASSISTANT_EMPTY')).toBeInTheDocument();
        expect(await screen.findByText('ASSISTANT_CONVERSATIONS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
