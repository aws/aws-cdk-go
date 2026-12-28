package awscloudwatch


// A row condition: the field must equal one of the values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   rowScope := &RowScope{
//   	Field: jsii.String("field"),
//   	Values: &[]*string{
//   		jsii.String("values"),
//   	},
//   }
//
type RowScope struct {
	// The field name, 1 to 256 characters, for example `service` or `attributes['env']`.
	Field *string `field:"required" json:"field" yaml:"field"`
	// 1 to 100 distinct values.
	Values *[]*string `field:"required" json:"values" yaml:"values"`
}

