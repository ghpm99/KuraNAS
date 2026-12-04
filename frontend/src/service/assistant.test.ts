jest.mock('.', () => ({
    apiBase: {
        post: jest.fn(),
        get: jest.fn(),
        delete: jest.fn(),
    },
}));

import { apiBase } from '.';
import {
    deleteConversation,
    getConversationMessages,
    listConversations,
    parseSSEBuffer,
    sendChatMessage,
    streamChatMessage,
    type ChatFailure,
    type ChatStreamCallbacks,
} from './assistant';

const mockedPost = apiBase.post as jest.Mock;
const mockedGet = apiBase.get as jest.Mock;
const mockedDelete = apiBase.delete as jest.Mock;

const makeCallbacks = (): ChatStreamCallbacks & {
    deltas: string[];
    done: unknown[];
    errors: number;
    failures: ChatFailure[];
} => {
    const deltas: string[] = [];
    const done: unknown[] = [];
    const failures: ChatFailure[] = [];
    let errors = 0;
    return {
        deltas,
        done,
        failures,
        get errors() {
            return errors;
        },
        onDelta: (delta) => deltas.push(delta),
        onDone: (response) => done.push(response),
        onError: (failure) => {
            failures.push(failure);
            errors += 1;
        },
    };
};

const streamResponse = (
    chunks: string[],
    init: {
        ok?: boolean;
        hasBody?: boolean;
        status?: number;
        text?: () => Promise<string>;
    } = {}
) => {
    const { ok = true, hasBody = true, status = 200, text = async () => '' } = init;
    let index = 0;
    const reader = {
        read: async () => {
            if (index < chunks.length) {
                return { done: false, value: new TextEncoder().encode(chunks[index++]) };
            }
            return { done: true, value: undefined };
        },
    };
    return { ok, status, text, body: hasBody ? { getReader: () => reader } : null };
};

describe('service/assistant REST', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('posts a new message with the conversation id', async () => {
        const response = {
            conversation_id: 4,
            message: { role: 'assistant', content: 'Tudo ótimo!' },
            model: 'm',
            provider: 'p',
        };
        mockedPost.mockResolvedValue({ data: response });

        const result = await sendChatMessage({ conversationId: 4, message: 'tudo bem?' });

        expect(mockedPost).toHaveBeenCalledWith('/assistant/chat', {
            conversation_id: 4,
            message: 'tudo bem?',
        });
        expect(result).toEqual(response);
    });

    it('omits the conversation id for a new conversation', async () => {
        mockedPost.mockResolvedValue({ data: {} });

        await sendChatMessage({ conversationId: null, message: 'oi' });

        expect(mockedPost).toHaveBeenCalledWith('/assistant/chat', {
            conversation_id: undefined,
            message: 'oi',
        });
    });

    it('sends retry_message_id when defined', async () => {
        mockedPost.mockResolvedValue({ data: {} });

        await sendChatMessage({ conversationId: 4, message: 'oi', retryMessageId: 9 });

        expect(mockedPost).toHaveBeenCalledWith('/assistant/chat', {
            conversation_id: 4,
            message: 'oi',
            retry_message_id: 9,
        });
    });

    it('lists conversations', async () => {
        const conversations = [{ id: 1, title: 'A', created_at: '', updated_at: '' }];
        mockedGet.mockResolvedValue({ data: conversations });

        const result = await listConversations();

        expect(mockedGet).toHaveBeenCalledWith('/assistant/conversations');
        expect(result).toEqual(conversations);
    });

    it('gets the messages of a conversation', async () => {
        mockedGet.mockResolvedValue({ data: [] });

        await getConversationMessages(7);

        expect(mockedGet).toHaveBeenCalledWith('/assistant/conversations/7/messages');
    });

    it('deletes a conversation', async () => {
        mockedDelete.mockResolvedValue({ data: { id: 7 } });

        await deleteConversation(7);

        expect(mockedDelete).toHaveBeenCalledWith('/assistant/conversations/7');
    });
});

describe('service/assistant parseSSEBuffer', () => {
    it('returns complete events and keeps the trailing partial chunk', () => {
        const buffer = 'event: delta\ndata: {"content":"a"}\n\nevent: delta\ndata: {"content":"b"';
        const { events, rest } = parseSSEBuffer(buffer);

        expect(events).toEqual([{ event: 'delta', data: '{"content":"a"}' }]);
        expect(rest).toBe('event: delta\ndata: {"content":"b"');
    });

    it('ignores blocks without a data line', () => {
        const { events } = parseSSEBuffer('event: ping\n\n');
        expect(events).toEqual([]);
    });
});

describe('service/assistant streamChatMessage', () => {
    const originalFetch = global.fetch;

    afterEach(() => {
        global.fetch = originalFetch;
    });

    it('sends the conversation id in the request body', async () => {
        const fetchMock = jest.fn().mockResolvedValue(
            streamResponse([
                'event: done\ndata: {"conversation_id":2,"message":{"role":"assistant","content":"hi"},"model":"m","provider":"p"}\n\n',
            ])
        );
        global.fetch = fetchMock;

        await streamChatMessage({ conversationId: 2, message: 'oi' }, makeCallbacks());

        expect(fetchMock).toHaveBeenCalledWith(
            expect.stringContaining('/assistant/chat/stream'),
            expect.objectContaining({
                body: JSON.stringify({ conversation_id: 2, message: 'oi' }),
            })
        );
    });

    it('emits deltas and the final done payload', async () => {
        const sse =
            'event: delta\ndata: {"content":"Olá"}\n\n' +
            'event: delta\ndata: {"content":", mundo"}\n\n' +
            'event: done\ndata: {"conversation_id":1,"message":{"role":"assistant","content":"Olá, mundo"},"model":"m","provider":"p"}\n\n';
        global.fetch = jest.fn().mockResolvedValue(streamResponse([sse]));

        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);

        expect(callbacks.deltas).toEqual(['Olá', ', mundo']);
        expect(callbacks.done).toHaveLength(1);
        expect(callbacks.errors).toBe(0);
    });

    it('reassembles events split across network chunks', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(
                streamResponse([
                    'event: delta\ndata: {"con',
                    'tent":"hi"}\n\nevent: done\ndata: {"conversation_id":1,"message":{"role":"assistant","content":"hi"},"model":"m","provider":"p"}\n\n',
                ])
            );

        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);

        expect(callbacks.deltas).toEqual(['hi']);
        expect(callbacks.done).toHaveLength(1);
    });

    it('calls onError when fetch rejects', async () => {
        global.fetch = jest.fn().mockRejectedValue(new Error('network'));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.errors).toBe(1);
    });

    it('passes the status and server message of a rejected request', async () => {
        global.fetch = jest.fn().mockResolvedValue(
            streamResponse([], {
                ok: false,
                status: 503,
                text: async () => '{"error":"provedor indisponivel"}',
            })
        );
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{ message: 'provedor indisponivel', status: 503 }]);
    });

    it('passes the saved conversation and message ids of a rejected request', async () => {
        global.fetch = jest.fn().mockResolvedValue(
            streamResponse([], {
                ok: false,
                status: 503,
                text: async () => '{"error":"sem IA","conversation_id":9,"message_id":21}',
            })
        );
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([
            { message: 'sem IA', status: 503, conversationId: 9, messageId: 21 },
        ]);
    });

    it('passes the saved ids of an error event and ignores non numeric ids', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValueOnce(
                streamResponse([
                    'event: error\ndata: {"error":"boom","conversation_id":9,"message_id":21}\n\n',
                ])
            )
            .mockResolvedValueOnce(
                streamResponse(['event: error\ndata: {"error":"boom","message_id":"x"}\n\n'])
            );
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([
            { message: 'boom', conversationId: 9, messageId: 21 },
            { message: 'boom' },
        ]);
    });

    it('passes only the status when the error body is not JSON', async () => {
        global.fetch = jest.fn().mockResolvedValue(
            streamResponse([], { ok: false, status: 500, text: async () => '<html>' })
        );
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{ status: 500 }]);
    });

    it('passes only the status when the error body cannot be read', async () => {
        global.fetch = jest.fn().mockResolvedValue(
            streamResponse([], {
                ok: false,
                status: 504,
                text: async () => {
                    throw new Error('unreadable');
                },
            })
        );
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{ status: 504 }]);
    });

    it('calls onError with an empty failure when the body is missing', async () => {
        global.fetch = jest.fn().mockResolvedValue(streamResponse([], { hasBody: false }));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('passes the server message of an error event', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: error\ndata: {"error":"boom"}\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{ message: 'boom' }]);
    });

    it('calls onError with an empty failure when the error event is unreadable', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: error\ndata: nope\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('calls onError with an empty failure when the network drops mid-stream', async () => {
        const reader = {
            read: jest
                .fn()
                .mockResolvedValueOnce({
                    done: false,
                    value: new TextEncoder().encode('event: delta\ndata: {"content":"x"}\n\n'),
                })
                .mockRejectedValueOnce(new Error('network')),
        };
        global.fetch = jest
            .fn()
            .mockResolvedValue({ ok: true, status: 200, body: { getReader: () => reader } });
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.deltas).toEqual(['x']);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('turns an invalid delta payload into an empty failure', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: delta\ndata: {not json\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.deltas).toEqual([]);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('turns a delta without content into an empty failure', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: delta\ndata: {"other":1}\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('turns an invalid done payload into an empty failure', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: done\ndata: {oops\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.done).toEqual([]);
        expect(callbacks.failures).toEqual([{}]);
    });

    it('sends retry_message_id in the stream body only when defined', async () => {
        const fetchMock = jest.fn().mockResolvedValue(streamResponse([]));
        global.fetch = fetchMock;

        await streamChatMessage(
            { conversationId: 2, message: 'oi', retryMessageId: 5 },
            makeCallbacks()
        );
        await streamChatMessage({ conversationId: 2, message: 'oi' }, makeCallbacks());

        expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({
            conversation_id: 2,
            message: 'oi',
            retry_message_id: 5,
        });
        expect(JSON.parse(fetchMock.mock.calls[1][1].body)).toEqual({
            conversation_id: 2,
            message: 'oi',
        });
        expect(fetchMock.mock.calls[1][1].body).not.toContain('retry_message_id');
    });

    it('calls onError when the stream ends without a done event', async () => {
        global.fetch = jest
            .fn()
            .mockResolvedValue(streamResponse(['event: delta\ndata: {"content":"x"}\n\n']));
        const callbacks = makeCallbacks();
        await streamChatMessage({ conversationId: null, message: 'oi' }, callbacks);
        expect(callbacks.deltas).toEqual(['x']);
        expect(callbacks.failures).toEqual([{}]);
    });
});
