package com.baiest.discipline.domain

/**
 * App versions are plain X.Y.Z. The version code is derived the same way as in
 * androidApp/build.gradle.kts (X*10000 + Y*100 + Z), so a release tag can be compared
 * with the installed build without downloading anything.
 */
object AppVersion {
    private val semver = Regex("""^(\d{1,3})\.(\d{1,2})\.(\d{1,2})$""")

    /** "1.2.3" or "1.2.3-debug" → 10203; null when it is not X.Y.Z. */
    fun code(name: String): Int? {
        val m = semver.find(name.substringBefore('-').trim()) ?: return null
        val (major, minor, patch) = m.destructured
        return major.toInt() * 10000 + minor.toInt() * 100 + patch.toInt()
    }

    /** "app-v1.2.3" with prefix "app-v" → "1.2.3"; null for any other tag. */
    fun fromTag(tag: String, prefix: String): String? {
        if (!tag.startsWith(prefix)) return null
        val name = tag.removePrefix(prefix)
        return name.takeIf { code(it) != null && !it.contains('-') }
    }
}
