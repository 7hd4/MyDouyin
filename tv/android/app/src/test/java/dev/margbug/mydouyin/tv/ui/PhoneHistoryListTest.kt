package dev.margbug.mydouyin.tv.ui

import androidx.activity.ComponentActivity
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.hasScrollToIndexAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performScrollToNode
import dev.margbug.mydouyin.tv.core.CoreClient
import dev.margbug.mydouyin.tv.core.CoreEndpoint
import dev.margbug.mydouyin.tv.core.CoreJson
import dev.margbug.mydouyin.tv.core.HistoryResponse
import dev.margbug.mydouyin.tv.core.MediaCard
import dev.margbug.mydouyin.tv.core.Mode
import java.util.concurrent.CopyOnWriteArrayList
import okhttp3.HttpUrl
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper

/** The phone's 片库 › 观看记录 against a stub Core that keeps [records] and answers by `limit`, as the real one does. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w390dp-h844dp-port-xhdpi")
class PhoneHistoryListTest {
    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()
    private val server = MockWebServer()
    private val asked = CopyOnWriteArrayList<HttpUrl>()
    private lateinit var vm: AppViewModel

    /** The core's records, newest first. */
    private var records: List<MediaCard> = emptyList()

    @Before fun setUp() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val url = request.requestUrl!!
                if (request.method != "GET" || url.encodedPath != "/api/v1/hub/history") return MockResponse().setBody("{}")
                asked += url
                val limit = url.queryParameter("limit")?.toIntOrNull()?.takeIf { it > 0 } ?: 500
                return MockResponse().setBody(CoreJson.encodeToString(HistoryResponse.serializer(), HistoryResponse(records.take(limit))))
            }
        }
        server.start()
        val app = compose.activity.application
        if (app.applicationInfo.nativeLibraryDir == null) app.applicationInfo.nativeLibraryDir = app.cacheDir.absolutePath
        vm = AppViewModel(app)
        await { vm.core != CoreUi.Starting }
        AppViewModel::class.java.getDeclaredField("client").apply {
            isAccessible = true
            set(vm, CoreClient(CoreEndpoint(apiBaseUrl = server.url("/").toString())))
        }
        AppViewModel::class.java.getDeclaredMethod("setCore", CoreUi::class.java).apply {
            isAccessible = true
            invoke(vm, CoreUi.Ready)
        }
    }

    @After fun tearDown() {
        compose.runOnIdle { vm.playback.close() }
        server.shutdown()
    }

    private fun await(ready: () -> Boolean) {
        compose.waitUntil(5_000) {
            ShadowLooper.idleMainLooper()
            ready()
        }
        compose.waitForIdle()
    }

    private fun openHistory() {
        compose.runOnIdle { vm.showPage(Page.HISTORY) }
        compose.setContent { CompositionLocalProvider(LocalIsTv provides false) { AppRoot(vm) } }
        await { vm.history is Load.Ready }
    }

    private fun list() = compose.onNode(hasScrollToIndexAction())

    /** #1116: 150 records all show, not the 60 the page used to ask for, the oldest last. */
    @Test fun showsEveryRecordPastSixty() {
        records = List(150) { MediaCard(Mode.DOUYIN, "d$it", "抖音视频 $it") }
        openHistory()
        compose.onNodeWithText("共 150 条记录").assertExists()
        list().performScrollToNode(hasText("抖音视频 149"))
        compose.onNodeWithText("抖音视频 149").assertExists()
        assertEquals(150, vm.history.valueOrNull?.size)
    }
}
