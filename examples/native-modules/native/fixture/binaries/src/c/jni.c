// The fixture's Android native library: JNI functions of
// land.tern.fixture.FixtureNative.
#include <jni.h>
#include "ternfixture.h"

JNIEXPORT jint JNICALL Java_land_tern_fixture_FixtureNative_sum(JNIEnv *env, jclass cls, jint a, jint b) {
	return ternfixture_sum(a, b);
}

JNIEXPORT jstring JNICALL Java_land_tern_fixture_FixtureNative_version(JNIEnv *env, jclass cls) {
	return (*env)->NewStringUTF(env, "fixture-c 1.0");
}
