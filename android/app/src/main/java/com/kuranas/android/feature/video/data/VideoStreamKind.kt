package com.kuranas.android.feature.video.data

enum class VideoStreamKind(val routeSegment: String?) {
    Direct(null),
    Remux("remux"),
    Transcode("transcode"),
}
