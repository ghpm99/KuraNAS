import { fireEvent, render, screen } from '@testing-library/react';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => key,
    }),
}));

import ConversationSidebar from './ConversationSidebar';
import type { Conversation } from '@/service/assistant';

const conversations: Conversation[] = [
    { id: 1, title: 'Primeira', created_at: '', updated_at: '' },
    { id: 2, title: '', created_at: '', updated_at: '' },
];

const baseProps = {
    conversations,
    activeId: 1 as number | null,
    onSelect: jest.fn(),
    onNew: jest.fn(),
    onDelete: jest.fn(),
};

describe('components/assistant/ConversationSidebar', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('renders with only the required props', () => {
        render(
            <ConversationSidebar
                conversations={[]}
                activeId={null}
                onSelect={jest.fn()}
                onNew={jest.fn()}
                onDelete={jest.fn()}
            />
        );

        expect(screen.getByText('ASSISTANT_NEW_CONVERSATION')).toBeInTheDocument();
    });

    it('shows a loading indicator while the list loads', () => {
        render(<ConversationSidebar {...baseProps} conversations={[]} isLoading />);

        expect(screen.getByLabelText('ASSISTANT_CONVERSATIONS_LOADING')).toBeInTheDocument();
        expect(screen.queryByText('ASSISTANT_NO_CONVERSATIONS')).not.toBeInTheDocument();
    });

    it('shows the error with the server message and retries through onReload', () => {
        const onReload = jest.fn();
        render(
            <ConversationSidebar
                {...baseProps}
                conversations={[]}
                loadError={{ message: 'Falha do servidor' }}
                onReload={onReload}
            />
        );

        expect(screen.getByText('ASSISTANT_CONVERSATIONS_LOAD_ERROR')).toBeInTheDocument();
        expect(screen.getByText('Falha do servidor')).toBeInTheDocument();
        expect(screen.queryByText('ASSISTANT_NO_CONVERSATIONS')).not.toBeInTheDocument();

        fireEvent.click(screen.getByText('TRY_AGAIN'));

        expect(onReload).toHaveBeenCalled();
    });

    it('keeps the listed conversations when a load error exists', () => {
        render(<ConversationSidebar {...baseProps} loadError={{}} />);

        expect(screen.getByText('Primeira')).toBeInTheDocument();
        expect(screen.queryByText('ASSISTANT_CONVERSATIONS_LOAD_ERROR')).not.toBeInTheDocument();
    });

    it('shows the empty state when there are no conversations', () => {
        render(<ConversationSidebar {...baseProps} conversations={[]} />);

        expect(screen.getByText('ASSISTANT_NO_CONVERSATIONS')).toBeInTheDocument();
    });

    it('renders conversations and falls back to a label for untitled ones', () => {
        render(<ConversationSidebar {...baseProps} />);

        expect(screen.getByText('Primeira')).toBeInTheDocument();
        expect(screen.getByText('ASSISTANT_UNTITLED')).toBeInTheDocument();
    });

    it('calls onNew when the new-conversation button is clicked', () => {
        const onNew = jest.fn();
        render(<ConversationSidebar {...baseProps} onNew={onNew} />);

        fireEvent.click(screen.getByText('ASSISTANT_NEW_CONVERSATION'));

        expect(onNew).toHaveBeenCalled();
    });

    it('calls onSelect when a conversation is clicked', () => {
        const onSelect = jest.fn();
        render(<ConversationSidebar {...baseProps} onSelect={onSelect} />);

        fireEvent.click(screen.getByText('Primeira'));

        expect(onSelect).toHaveBeenCalledWith(1);
    });

    it('asks for confirmation with the conversation title before deleting', () => {
        const onSelect = jest.fn();
        const onDelete = jest.fn();
        render(<ConversationSidebar {...baseProps} onSelect={onSelect} onDelete={onDelete} />);

        fireEvent.click(screen.getAllByLabelText('ASSISTANT_DELETE_CONVERSATION')[0]!);

        expect(screen.getByText('ASSISTANT_DELETE_CONFIRM_TITLE')).toBeInTheDocument();
        expect(onDelete).not.toHaveBeenCalled();
        expect(onSelect).not.toHaveBeenCalled();
    });

    it('does not delete when the confirmation is cancelled', () => {
        const onDelete = jest.fn();
        render(<ConversationSidebar {...baseProps} onDelete={onDelete} />);

        fireEvent.click(screen.getAllByLabelText('ASSISTANT_DELETE_CONVERSATION')[0]!);
        fireEvent.click(screen.getByText('ACTION_CANCEL'));

        expect(onDelete).not.toHaveBeenCalled();
    });

    it('deletes the conversation once the confirmation is accepted', () => {
        const onDelete = jest.fn();
        render(<ConversationSidebar {...baseProps} onDelete={onDelete} />);

        fireEvent.click(screen.getAllByLabelText('ASSISTANT_DELETE_CONVERSATION')[0]!);
        fireEvent.click(screen.getByText('ASSISTANT_DELETE_CONFIRM_ACTION'));

        expect(onDelete).toHaveBeenCalledWith(1);
    });

});
