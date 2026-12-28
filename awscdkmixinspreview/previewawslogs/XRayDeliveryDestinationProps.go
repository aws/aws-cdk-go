package previewawslogs


// Properties for XRay delivery destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   const xRayDeliveryDestinationProps: logs.XRayDeliveryDestinationProps = {
//     sourceResource: 'sourceResource',
//   };
//
// Experimental.
type XRayDeliveryDestinationProps struct {
	// Arn of the source resource.
	// Experimental.
	SourceResource *string `field:"required" json:"sourceResource" yaml:"sourceResource"`
}

