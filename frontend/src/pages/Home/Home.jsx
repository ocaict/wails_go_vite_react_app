import { useEffect, useState } from "react";
import Button from "@mui/material/Button";

import "./Home.scss";
import { EventsOn } from "../../../wailsjs/runtime/runtime";
import { Greet, ToggleFullScreen } from "../../../wailsjs/go/main/App";
import Typography from "@mui/material/Typography";
import Card from "@mui/material/Card";
import CardHeader from "@mui/material/CardHeader";
import CardContent from "@mui/material/CardContent";
import Container from "@mui/material/Container";
import { Link } from "react-router";

function Home() {
  const [resultText, setResultText] = useState(
    "Please enter your name below 👇"
  );
  const [fileContent, setFileContent] = useState("");

  useEffect(() => {
    EventsOn("fileContent", (content) => {
      setFileContent(content);
    });
  }, []);

  const [name, setName] = useState("");
  const updateName = (e) => setName(e.target.value);
  const updateResultText = (result) => setResultText(result);

  function greet() {
    Greet(name).then(updateResultText);
  }
  const toggleFullScreen = async () => {
    await ToggleFullScreen();
  };

  return (
    <Container>
      <div id="Home">
        {fileContent && (
          <Card
            sx={{
              margin: 2,
              backgroundColor: "rgba(27, 38, 54, 1)",
              color: "whitesmoke",
              textAlign: "left",
            }}
            variant="outlined"
          >
            <CardHeader color="primary">
              <Typography variant="h6">File Content</Typography>
            </CardHeader>
            <CardContent>
              {/* Display the file content and render line breaks */}
              <Typography dangerouslySetInnerHTML={{ __html: fileContent }} />
            </CardContent>
          </Card>
        )}

        <div id="result" className="result">
          {resultText}
        </div>
        <div id="input" className="input-box">
          <input
            id="name"
            className="input"
            onChange={updateName}
            autoComplete="off"
            name="input"
            type="text"
          />
          <br />
          <Button variant="contained" onClick={greet}>
            Greet
          </Button>
          <br />

          <Button variant="contained" onClick={toggleFullScreen}>
            Toggle Fullscreen
          </Button>
          <br />
          <Link to={"/services"}>Services</Link>
        </div>
      </div>
    </Container>
  );
}

export default Home;
