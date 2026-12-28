package awscloudwatch


// A group of row conditions that a row must all match.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   rowScopeGroup := &RowScopeGroup{
//   	Conditions: &[]RowScope{
//   		&RowScope{
//   			Field: jsii.String("field"),
//   			Values: &[]*string{
//   				jsii.String("values"),
//   			},
//   		},
//   	},
//   }
//
type RowScopeGroup struct {
	// 1 to 20 conditions.
	Conditions *[]*RowScope `field:"required" json:"conditions" yaml:"conditions"`
}

