
import java.util.Scanner;
import java.util.Stack;
import java.util.TreeSet;

public class BDidNotGoToPrint {
    public static void main(String[] args) {
        Scanner sc = new Scanner(System.in);

        int t = sc.nextInt();

        while (t-- > 0) { 
            int n = sc.nextInt();
            String comm = sc.next();

            Stack<Integer> paperSt = new Stack<>();
            TreeSet<Integer> printed = new TreeSet<>();

            for(int i = 0; i < n; i++) {
                if(comm.charAt(i) == '1') {
                    paperSt.push(i + 1);
                } else if (comm.charAt(i) == '2') {
                    if(!paperSt.isEmpty()) {
                        paperSt.pop();
                        printed.add(i+1);
                    }
                }
            }

            while (!paperSt.isEmpty()) { 
                printed.add(paperSt.pop());
            }

            System.out.println(printed.size());

            for(Integer i : printed) {
                System.out.print(i + " ");
            }
            System.out.println();

        }

        sc.close();
    }
}
