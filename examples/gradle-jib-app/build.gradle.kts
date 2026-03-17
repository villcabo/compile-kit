plugins {
    kotlin("jvm") version "1.9.0"
    id("com.google.cloud.tools.jib") version "3.4.0"
}

group = "com.example"
version = "1.2.0"

repositories {
    mavenCentral()
}

jib {
    from {
        image = "eclipse-temurin:17-jre"
    }
    to {
        image = "registry.example.com/gradle-jib-app"
        tags = setOf("latest")
    }
    container {
        mainClass = "com.example.MainKt"
        ports = listOf("8080")
    }
}
