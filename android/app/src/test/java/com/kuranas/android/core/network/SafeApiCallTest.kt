package com.kuranas.android.core.network

import kotlinx.coroutines.test.runTest
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class SafeApiCallTest {

    @Before
    fun installFakeTexts() {
        NetworkErrorTextsRegistry.install(FakeNetworkErrorTexts)
    }

    private fun httpException(code: Int, body: String): HttpException =
        HttpException(Response.error<Any>(code, body.toResponseBody("application/json".toMediaType())))

    @Test
    fun `erro http com corpo do servidor mostra a mensagem do servidor`() = runTest {
        val outcome = safeApiCall<Unit> { throw httpException(403, """{"error":"acesso negado"}""") }

        assertEquals(AppResult.Error("acesso negado", 403), outcome)
    }

    @Test
    fun `erro http sem corpo usa o texto traduzido`() = runTest {
        val outcome = safeApiCall<Unit> { throw httpException(500, "") }

        assertEquals(AppResult.Error(FakeNetworkErrorTexts.httpErrorText(500), 500), outcome)
    }

    @Test
    fun `IOException usa o texto traduzido de sem conexao`() = runTest {
        val outcome = safeApiCall<Unit> { throw java.io.IOException("socket closed") }

        assertEquals(AppResult.Error(FakeNetworkErrorTexts.NO_CONNECTION), outcome)
    }

    @Test
    fun `outra excecao usa o texto generico e nunca a mensagem da excecao`() = runTest {
        val outcome = safeApiCall<Unit> { throw IllegalStateException("detalhe interno") }

        assertEquals(AppResult.Error(FakeNetworkErrorTexts.UNEXPECTED), outcome)
    }
}
