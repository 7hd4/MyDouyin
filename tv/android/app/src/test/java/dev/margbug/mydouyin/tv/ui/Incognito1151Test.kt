package dev.margbug.mydouyin.tv.ui

import androidx.activity.ComponentActivity
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.unit.dp
import dev.margbug.mydouyin.tv.core.CoreClient
import dev.margbug.mydouyin.tv.core.CoreEndpoint
import dev.margbug.mydouyin.tv.core.INCOGNITO_HISTORY_NOTE
import dev.margbug.mydouyin.tv.core.Mode
import dev.margbug.mydouyin.tv.remote.UiIntent
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.After
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper

/** #1151: 无痕模式 saved in 设置 empties 继续观看 with a note at once, and turned off brings the records back. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w960dp-h540dp-land-television-xhdpi")
class Incognito1151Test {

    @get:Rule
    val composeRule = createAndroidComposeRule<ComponentActivity>()

    private lateinit var server: MockWebServer
    private val incognito = AtomicBoolean(false)

    @Before
    fun setUp() {
        server = MockWebServer()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val url = request.requestUrl ?: return MockResponse().setResponseCode(404)
                return when {
                    url.encodedPath == "/api/v1/settings" && request.method == "PUT" -> {
                        val body = request.body.readUtf8()
                        incognito.set(body.contains("\"incognito\":true"))
                        MockResponse().setBody(body)
                    }
                    // The core lists nothing while 无痕模式 is on.
                    url.encodedPath == "/api/v1/hub/history" -> MockResponse().setBody(
                        if (incognito.get()) """{"items":[],"modes":[]}"""
                        else """{"items":[{"source":"bili","id":"h1","title":"旧记录","progressSec":5,"durationSec":100}],"modes":["bili"]}""",
                    )
                    url.encodedPath == "/api/v1/modes/douyin/channels" ->
                        MockResponse().setBody("""{"channels":[{"id":"recommend","title":"推荐","kind":"grid"}]}""")
                    url.encodedPath == "/api/v1/auth/status" -> MockResponse().setBody("""{"modes":{}}""")
                    url.encodedPath == "/api/v1/update" -> MockResponse().setBody("""{"current":"0.3.0","latest":"0.3.0","newer":false}""")
                    url.encodedPath == "/api/v1/companion/status" -> MockResponse().setBody("""{"paired":false,"online":false}""")
                    else -> MockResponse().setBody("{}")
                }
            }
        }
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    private fun readyVm(): AppViewModel {
        val app = RuntimeEnvironment.getApplication()
        if (app.applicationInfo.nativeLibraryDir == null) app.applicationInfo.nativeLibraryDir = app.cacheDir.absolutePath
        val sleepScope = TestScope(StandardTestDispatcher())
        val vm = AppViewModel(app, sleepScope = sleepScope, sleepClockMs = { sleepScope.testScheduler.currentTime })
        val deadline = System.currentTimeMillis() + 5_000
        while (vm.core == CoreUi.Starting && System.currentTimeMillis() < deadline) {
            Thread.sleep(10)
            ShadowLooper.idleMainLooper()
        }
        val endpoint = CoreEndpoint(apiBaseUrl = server.url("/").toString(), token = "t", remoteWebUrl = "http://192.168.1.50:43218/")
        AppViewModel::class.java.getDeclaredField("client").apply {
            isAccessible = true
            set(vm, CoreClient(endpoint))
        }
        AppViewModel::class.java.declaredMethods.first { it.name == "setCore" }.apply {
            isAccessible = true
            invoke(vm, CoreUi.Ready)
        }
        vm.selectMode(Mode.DOUYIN)
        return vm
    }

    private fun awaitHistory(vm: AppViewModel, size: Int) = composeRule.waitUntil(3_000) {
        ShadowLooper.idleMainLooper()
        vm.history.valueOrNull?.size == size
    }

    @Test
    fun incognitoHidesContinueWatchingWithANoteAndTurningItOffBringsItBack() {
        val vm = readyVm()
        composeRule.setContent {
            CompositionLocalProvider(LocalIsTv provides true) {
                Box(Modifier.size(960.dp, 540.dp)) { AppRoot(vm) }
            }
        }
        composeRule.runOnIdle {
            vm.showPage(Page.HISTORY)
            vm.intent(UiIntent.EnterContent)
        }
        awaitHistory(vm, 1)
        composeRule.onNodeWithText("旧记录").assertExists()

        composeRule.runOnIdle { vm.updateSettings { it.copy(incognito = true) } }
        awaitHistory(vm, 0)
        composeRule.waitForIdle()
        composeRule.onNodeWithText(INCOGNITO_HISTORY_NOTE).assertExists()
        assertTrue(vm.settings.incognito)

        composeRule.runOnIdle { vm.updateSettings { it.copy(incognito = false) } }
        awaitHistory(vm, 1)
        composeRule.waitForIdle()
        composeRule.onNodeWithText("旧记录").assertExists()
    }
}
