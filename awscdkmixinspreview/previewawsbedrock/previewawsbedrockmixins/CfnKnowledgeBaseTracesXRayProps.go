package previewawsbedrockmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnKnowledgeBaseTracesXRayProps := &CfnKnowledgeBaseTracesXRayProps{
//   	RecordFields: &[]CfnKnowledgeBaseTracesRecordFields{
//   		awscdkmixinspreview.Mixins.CfnKnowledgeBaseTracesRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnKnowledgeBaseTracesXRayProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnKnowledgeBaseTracesRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

