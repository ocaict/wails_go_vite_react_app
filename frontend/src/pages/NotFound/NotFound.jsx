import { Link } from "react-router";

const NotFound = () => {
  return (
    <div>
      <h1>The content you are looking for is not available</h1>

      <Link to={"/"}>Home</Link>
    </div>
  );
};

export default NotFound;
