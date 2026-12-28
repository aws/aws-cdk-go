package previewawsimagebuilderevents


// Type definition for ImageState.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as imagebuilder_events } from '@aws-cdk/mixins-preview/aws-imagebuilder';
//   const imageState: imagebuilder_events.EC2ImageBuilderImageStateChange.ImageState = {
//     reason: ['reason'],
//     status: ['status'],
//   };
//
// Experimental.
type EC2ImageBuilderImageStateChange_ImageState struct {
	// reason property.
	//
	// Specify an array of string values to match this event if the actual value of reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
}

