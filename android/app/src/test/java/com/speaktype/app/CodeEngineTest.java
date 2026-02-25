package com.speaktype.app;

import org.json.JSONObject;
import org.junit.Test;

import static org.junit.Assert.*;

public class CodeEngineTest {

    @Test
    public void generatesHtmlLoginForm() throws Exception {
        JSONObject res = CodeEngine.process("create a login form", "en-IN", "code", "html");
        JSONObject inner = res.getJSONObject("result");
        assertEquals("code", inner.getString("kind"));
        assertEquals("html", inner.getString("detectedCodeLang"));
        assertTrue(inner.getString("output").contains("login-form"));
    }

    @Test
    public void normalizesHinglishToHtml() throws Exception {
        JSONObject res = CodeEngine.process("ek login form banao", "en-IN", "code", "auto");
        JSONObject inner = res.getJSONObject("result");
        assertEquals("html", inner.getString("detectedCodeLang"));
        assertTrue(inner.getString("output").contains("<input id=\"password\""));
    }

    @Test
    public void generatesPythonEmailValidator() throws Exception {
        JSONObject res = CodeEngine.process("validate email", "en-US", "code", "python");
        JSONObject inner = res.getJSONObject("result");
        assertEquals("python", inner.getString("detectedCodeLang"));
        assertTrue(inner.getString("output").contains("def is_valid_email"));
    }

    @Test
    public void formatsDictationPunctuation() throws Exception {
        JSONObject res = CodeEngine.process("hello comma world question mark", "en-PK", "dictate", "auto");
        JSONObject inner = res.getJSONObject("result");
        assertEquals("text", inner.getString("kind"));
        assertEquals("Hello, world?", inner.getString("output"));
    }

    @Test
    public void generatesSqlTableAndAssistantIntent() throws Exception {
        JSONObject sql = CodeEngine.process("create table users", "en-IN", "code", "sql");
        assertTrue(sql.getJSONObject("result").getString("output").contains("CREATE TABLE IF NOT EXISTS users"));

        JSONObject asst = CodeEngine.process("google golang tutorials", "en-US", "assistant", "auto");
        assertEquals("google_search", asst.getJSONObject("result").getString("action"));
    }
}
