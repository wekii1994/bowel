import java.util.Properties

plugins {
    id("com.android.application")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

// android/key.properties (storeFile, storePassword, keyAlias, keyPassword) holds
// the release key. The release workflow writes it; it is never committed.
val releaseKey = rootProject.file("key.properties").takeIf { it.exists() }?.let { file ->
    Properties().apply { file.inputStream().use { load(it) } }
}

android {
    namespace = "com.oboo.bowel"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        // TODO: Specify your own unique Application ID (https://developer.android.com/studio/build/application-id.html).
        applicationId = "com.oboo.bowel"
        // You can update the following values to match your application needs.
        // For more information, see: https://flutter.dev/to/review-gradle-config.
        // Process.destroyForcibly and isAlive need 26.
        minSdk = 26
        targetSdk = flutter.targetSdkVersion
        // Uses the version code from pubspec.yaml. When using split APKs, 1000 * ABI_VERSION
        // is added automatically by Flutter. (https://developer.android.com/studio/build/configure-apk-splits#configure-APK-versions)
        // You can force using the value of versionCode by specifying the `-P force-version-code-ignoring-abi=true`
        // flag during build.
        versionCode = flutter.versionCode
        versionName = flutter.versionName
        // Build only arm64-v8a as requested for this fork.
        ndk {
            abiFilters.clear()
            abiFilters += "arm64-v8a"
        }
    }

    packaging {
        // libmihomo.so and liblauncher.so are executables: they have to exist
        // as files in the app's native library folder.
        jniLibs { useLegacyPackaging = true }
    }

    // The rule data mihomo needs in its folder, the same files as the desktop's.
    sourceSets["main"].assets.srcDir("../../../../resources/geo")

    val defaultKeystore = file("bowel.jks")
    val hasSigningKey = releaseKey != null || defaultKeystore.exists()

    signingConfigs {
        if (hasSigningKey) {
            create("release") {
                if (releaseKey != null) {
                    storeFile = rootProject.file(releaseKey.getProperty("storeFile"))
                    storePassword = releaseKey.getProperty("storePassword")
                    keyAlias = releaseKey.getProperty("keyAlias")
                    keyPassword = releaseKey.getProperty("keyPassword")
                } else {
                    storeFile = defaultKeystore
                    storePassword = "android"
                    keyAlias = "bowel"
                    keyPassword = "android"
                }
                // With minSdk 26 the v1 (JAR) signature is off by default, and
                // some phones' installers (vivo, HONOR) reject an APK without it.
                enableV1Signing = true
                enableV2Signing = true
            }
        }
    }

    buildTypes {
        release {
            // The debug key keeps `flutter run --release` working without the release key.
            signingConfig = signingConfigs.getByName(if (hasSigningKey) "release" else "debug")
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}

dependencies {
    // Built by mobile/android/build.sh. It does not link mihomo.
    implementation(files("libs/bridge.aar"))
    // QR scanning without Google Play services, which many phones here lack.
    implementation("com.journeyapps:zxing-android-embedded:4.3.0")
    // The plain Kotlin under src/test (Pickers), run with `gradle :app:testDebugUnitTest`.
    testImplementation("junit:junit:4.13.2")
}
