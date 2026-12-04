import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ConversationSidebar from './ConversationSidebar';

describe('ConversationSidebar without mocks', () => {
    it('mounts with no conversations and shows the new conversation button and the empty state', () => {
        renderWithoutBackend(
            <ConversationSidebar
                conversations={[]}
                activeId={null}
                onSelect={() => undefined}
                onNew={() => undefined}
                onDelete={() => undefined}
            />
        );

        expect(screen.getByRole('button', { name: 'ASSISTANT_NEW_CONVERSATION' })).toBeInTheDocument();
        expect(screen.getByText('ASSISTANT_NO_CONVERSATIONS')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
