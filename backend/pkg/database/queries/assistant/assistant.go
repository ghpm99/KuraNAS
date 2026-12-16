package queries

import (
	_ "embed"
)

//go:embed insert_conversation.sql
var InsertConversationQuery string

//go:embed list_conversations.sql
var ListConversationsQuery string

//go:embed conversation_exists.sql
var ConversationExistsQuery string

//go:embed touch_conversation.sql
var TouchConversationQuery string

//go:embed delete_conversation.sql
var DeleteConversationQuery string

//go:embed insert_message.sql
var InsertMessageQuery string

//go:embed list_messages.sql
var ListMessagesQuery string

//go:embed get_message_in_conversation.sql
var GetMessageInConversationQuery string

//go:embed update_message_status.sql
var UpdateMessageStatusQuery string

//go:embed get_conversation_provider_session.sql
var GetConversationProviderSessionQuery string

//go:embed set_conversation_provider_session.sql
var SetConversationProviderSessionQuery string
