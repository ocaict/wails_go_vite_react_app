import Container from "@mui/material/Container";
import Typography from "@mui/material/Typography";
import React from "react";
import { Link } from "react-router";

const Services = () => {
  return (
    <Container>
      <Typography>Services</Typography>

      <Link to={"/"}>Home</Link>
    </Container>
  );
};

export default Services;
