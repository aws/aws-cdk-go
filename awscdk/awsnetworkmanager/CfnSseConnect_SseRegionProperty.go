package awsnetworkmanager


// A region participating in an SSE connect and its per-region peer health status.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sseRegionProperty := &SseRegionProperty{
//   	RegionName: jsii.String("regionName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkmanager-sseconnect-sseregion.html
//
type CfnSseConnect_SseRegionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkmanager-sseconnect-sseregion.html#cfn-networkmanager-sseconnect-sseregion-regionname
	//
	RegionName *string `field:"required" json:"regionName" yaml:"regionName"`
}

