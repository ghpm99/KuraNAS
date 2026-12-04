import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import ChatScreen from './ChatScreen';
import { apiBase } from '@/service';
import { sendChatMessage, streamChatMessage } from '@/service/assistant';

// Seam test: apiBase is mocked for the conversations list + delete; the chat
// send goes through the real streamChatMessage (fetch). The real ChatScreen +
// useAssistantChat + service/assistant.ts run, so each command asserts the exact
// endpoint/payload the backend assistant handlers decode.
jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock; delete: jest.Mock };

describe('components/assistant/ChatScreen (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockResolvedValue({ data: [{ id: 3, title: 'Conversa' }] });
		mockedApi.delete.mockResolvedValue({ data: undefined });
		global.fetch = jest.fn().mockResolvedValue({
			ok: true,
			body: { getReader: () => ({ read: () => Promise.resolve({ done: true }) }) },
		}) as unknown as typeof fetch;
	});

	it('sending a message POSTs the message body to /assistant/chat/stream', async () => {
		render(<ChatScreen />);

		fireEvent.change(screen.getByLabelText('ASSISTANT_PLACEHOLDER'), {
			target: { value: 'Olá assistente' },
		});
		fireEvent.click(screen.getByLabelText('ASSISTANT_SEND'));

		await waitFor(() => expect(global.fetch).toHaveBeenCalledTimes(1));
		const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
		expect(String(url)).toContain('/assistant/chat/stream');
		expect(init.method).toBe('POST');
		expect(JSON.parse(init.body)).toEqual({ message: 'Olá assistente' });
	});

	it('streaming a message in a conversation with a retry POSTs conversation_id and retry_message_id', async () => {
		await streamChatMessage(
			{ conversationId: 3, message: 'Olá', retryMessageId: 11 },
			{ onDelta: jest.fn(), onDone: jest.fn(), onError: jest.fn() }
		);

		const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
		expect(String(url)).toContain('/assistant/chat/stream');
		expect(JSON.parse(init.body)).toEqual({
			conversation_id: 3,
			message: 'Olá',
			retry_message_id: 11,
		});
	});

	it('sending a retry through the non-streaming endpoint POSTs the same body', async () => {
		mockedApi.post.mockResolvedValue({ data: {} });

		await sendChatMessage({ conversationId: 3, message: 'Olá', retryMessageId: 11 });

		expect(mockedApi.post).toHaveBeenCalledWith('/assistant/chat', {
			conversation_id: 3,
			message: 'Olá',
			retry_message_id: 11,
		});
	});

	it('deleting a conversation issues DELETE /assistant/conversations/:id', async () => {
		render(<ChatScreen />);
		await screen.findByText('Conversa');

		fireEvent.click(screen.getByLabelText('ASSISTANT_DELETE_CONVERSATION'));

		await waitFor(() =>
			expect(mockedApi.delete).toHaveBeenCalledWith('/assistant/conversations/3')
		);
	});
});
