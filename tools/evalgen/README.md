# evalgen

`evalgen` is a code transformer that takes the engine eval package and rewrites it for the tuner.

The tuner eval package has coeff tracing, so gradient calculations can be omitted for parameters not affecting the eval function for a given position.
