package com.baiest.discipline.domain

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull
import kotlin.test.assertTrue

class AppVersionTest {
    @Test
    fun codeMatchesGradleFormula() {
        assertEquals(100, AppVersion.code("0.1.0"))
        assertEquals(10203, AppVersion.code("1.2.3"))
        assertEquals(100, AppVersion.code("0.1.0-debug"))
        assertNull(AppVersion.code("1.2"))
        assertNull(AppVersion.code("abc"))
    }

    @Test
    fun codesOrderLikeVersions() {
        assertTrue(AppVersion.code("0.10.0")!! > AppVersion.code("0.9.9")!!)
        assertTrue(AppVersion.code("1.0.0")!! > AppVersion.code("0.99.99")!!)
    }

    @Test
    fun tagNeedsPrefixAndPlainVersion() {
        assertEquals("1.2.3", AppVersion.fromTag("app-v1.2.3", "app-v"))
        assertNull(AppVersion.fromTag("v1.2.3", "app-v"))
        assertNull(AppVersion.fromTag("app-v1.2.3-beta", "app-v"))
        assertNull(AppVersion.fromTag("app-vnext", "app-v"))
    }
}
